# 🐾 dibbler

> Tired of the `lsof -i :3000` + `kill -9 <PID>` two-step? **dibbler** is a focused TUI that hunts the port, shows you what owns it, and kills it with one keypress.

[![Go Version](https://img.shields.io/badge/go-1.21%2B-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-yellow.svg)](./LICENSE)
[![Platforms](https://img.shields.io/badge/platforms-linux%20%7C%20macOS-important)](#platform-support)
[![Buy Me a Coffee](https://img.shields.io/badge/buy%20me%20a%20coffee-ffdd00?logo=buy-me-a-coffee&logoColor=black)](https://buymeacoffee.com/iamkorun)

## The problem

You run your dev server on :3000. It crashes weird. You ctrl-c. It still holds the port. You try again. `bind: address already in use`. Now you're digging:

```sh
$ lsof -i :3000
COMMAND   PID USER   FD   TYPE  DEVICE SIZE/OFF NODE NAME
node    48213 kay   23u  IPv6 0x9f...      0t0  TCP *:3000 (LISTEN)
$ kill -9 48213
```

Two commands, copy-paste a PID, hope you grabbed the right digits. Multiple times a day.

## The solution

**dibbler** is a single-binary Go TUI. It lists every listening TCP/UDP port with the owning process, lets you fuzzy-filter by port or name, and kills the selected process with `k` → `y`. SIGTERM first, SIGKILL after 2s if it ignores you. That's the whole tool.

Named after the [dibbler](https://en.wikipedia.org/wiki/Dibbler), a small nocturnal Australian marsupial that hunts its prey with teeth-first commitment. Feels right for a port killer.

## Demo

```text
  🐾 dibbler                              listening · 14 ports · paused:no

  / node                                                          [filter]

  PROTO  PORT    PID     PROCESS
▶ tcp    3000    48213   node
  tcp    5173    48901   node
  tcp    8080    12044   node

  ↑/↓ nav   / filter   k kill   p pause   r refresh   q quit
```

## Install

```sh
go install github.com/iamkorun/dibbler@latest
```

Or grab a prebuilt binary from the [releases page](https://github.com/iamkorun/dibbler/releases).

## Usage

Just run it:

```sh
dibbler
```

### Keybindings

| Key           | Action                                          |
| ------------- | ----------------------------------------------- |
| `↑` / `↓`     | navigate                                        |
| `j`           | navigate down (vim-style)                       |
| `/`           | open fuzzy filter (port number or process name) |
| `Esc`         | clear filter / cancel confirmation              |
| `k`           | kill selected process (y/N confirmation)        |
| `p`           | toggle auto-refresh (every 2s)                  |
| `r`           | force refresh now                               |
| `q`, `Ctrl+C` | quit                                            |

dibbler will **never** try to kill PID ≤ 1. Kill sends `SIGTERM` first, waits 2 seconds, then falls back to `SIGKILL` if the process is still around.

## Platform support

| Platform | Status | How it reads ports            |
| -------- | ------ | ----------------------------- |
| Linux    | ✅     | `ss -tulpn`                   |
| macOS    | ✅     | `lsof -iP -iTCP -sTCP:LISTEN` |
| Windows  | ❌     | planned (`netstat -ano`)      |

## Contributing

Issues and PRs welcome. Keep it small — dibbler does one thing.

## License

MIT © iamkorun

---

## Star History

<a href="https://star-history.com/#iamkorun/dibbler&Date">
  <img src="https://api.star-history.com/svg?repos=iamkorun/dibbler&type=Date" alt="Star History Chart" width="600">
</a>

---

<p align="center">
  <a href="https://buymeacoffee.com/iamkorun"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me a Coffee" width="200"></a>
</p>
