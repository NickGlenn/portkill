# portkill

Kill the process listening on a local TCP port. Works on macOS, Linux, and Windows.

```sh
portkill 4711          # SIGTERM, then SIGKILL if still running after 5s
portkill --force 4711  # SIGKILL immediately
```

```
killed node (pid 1234) on port 4711
```

Every process listening on the port is killed (e.g. separate IPv4 and IPv6 listeners).

## Install

```sh
go install github.com/NickGlenn/portkill@latest
```

## Notes

- Flags must come before the port: `portkill --force 4711`.
- On Windows there is no SIGTERM equivalent, so processes are always killed immediately.
- Killing processes owned by other users needs `sudo` (or an admin shell on Windows).

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | All processes killed |
| 1 | Nothing listening on the port, or a kill failed |
| 2 | Bad usage or invalid port |
