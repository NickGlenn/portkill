// portkill kills the process(es) listening on a local TCP port.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// gracePeriod is how long a process gets to exit after SIGTERM before SIGKILL.
const gracePeriod = 5 * time.Second

func main() {
	force := flag.Bool("force", false, "skip SIGTERM and kill immediately")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: portkill [--force] <port>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	port, err := strconv.ParseUint(flag.Arg(0), 10, 16)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid port %q\n", flag.Arg(0))
		os.Exit(2)
	}

	conns, err := net.Connections("tcp")
	if err != nil {
		fmt.Fprintln(os.Stderr, "listing connections:", err)
		os.Exit(1)
	}

	// A server may listen on both IPv4 and IPv6, so dedupe PIDs.
	pids := map[int32]bool{}
	for _, c := range conns {
		if c.Status == "LISTEN" && c.Laddr.Port == uint32(port) && c.Pid > 0 {
			pids[c.Pid] = true
		}
	}
	if len(pids) == 0 {
		fmt.Fprintf(os.Stderr, "nothing listening on port %d\n", port)
		os.Exit(1)
	}

	failed := false
	for pid := range pids {
		name := "?"
		p, err := process.NewProcess(pid)
		if err == nil {
			if n, e := p.Name(); e == nil {
				name = n
			}
			if *force {
				err = p.Kill()
			} else {
				err = terminate(p)
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to kill %s (pid %d): %v\n", name, pid, err)
			failed = true
			continue
		}
		fmt.Printf("killed %s (pid %d) on port %d\n", name, pid, port)
	}
	if failed {
		os.Exit(1)
	}
}

// terminate sends SIGTERM and falls back to SIGKILL if the process is still
// running after gracePeriod. On Windows, Terminate is already a hard kill.
func terminate(p *process.Process) error {
	if err := p.Terminate(); err != nil {
		return err
	}
	for deadline := time.Now().Add(gracePeriod); time.Now().Before(deadline); {
		if running, err := p.IsRunning(); err == nil && !running {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return p.Kill()
}
