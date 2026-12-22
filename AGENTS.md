# Agent instructions

Keep this project as agent-agnostic as possible.

## Rule: No direct commits to main

- Never commit directly to `main`. Every change, however small, goes on a branch and lands through a pull request.
- Branch names never contain a slash. Use hyphens, with a conventional prefix word such as `feat-`, `fix-`, `docs-` or `chore-`.
- Always fetch the latest `main` before starting new work.
- Never push to `main`, force-push to `main`, or merge a PR without the owner's approval.
- The initial scaffold commit is the only exception, and it is already made.

## Rule: Commits

- Use conventional commits (`feat:`, `fix:`, `docs:`, `chore:`).
- Never add anything agent related to commit messages or co-authorship.

## Rule: Stream stability

Nothing in a deploy may restart OBS or any ingest process while a stream is live. Restarting `activeirld` itself is always fine. See the Nomad IRL `AGENTS.md` for the full reasoning.

## Rule: Secrets

Never commit tokens, passwords, config files or databases.

## Rule: Code style

- Run `gofmt` on all Go source after any change.
- No underscores or spaces in filenames. Use hyphens.
- No extensions on executable scripts.
- Single-line paragraphs in markdown, sentence case for titles.
- When a document refers to another document in this repository, link to it with a path relative to the current document, for example `[the FAQ](docs/development-faq.md)` from the root and `[the rules](../AGENTS.md)` from `docs/`. Never write a bare path or an absolute URL for it.

## Rule: Remote access to the OBS machine

An IRL streamer must always be able to fix a serious failure while away from home. Access comes in three levels, and each level exists so the next one is rarely needed.

1. **The Android app through `activeirld`, for everything about the live stream.**
   - This includes seeing OBS (a live preview of the program output and audio levels, not just status), managing it (scenes, sources, outputs, settings) and restarting it, all the way to a full restart of OBS itself.
   - The daemon runs with the permissions needed to stop, start and supervise OBS, and it keeps running when OBS crashes or hangs.
   - Restarting OBS during a live stream is allowed because it is what you do when OBS is broken. It asks for explicit confirmation first, since it ends the stream.
   - Starting OBS must not stop at a prompt that needs someone at the screen (for example the crash recovery dialog).
2. **A shell on the machine, for debugging the daemon and the system.** This does not depend on `activeirld` working.
3. **Full desktop access, as if sitting in front of the machine. Rare, for extreme cases only.** If a problem needs the desktop, treat that as a gap and work to close it at level 1.

Reaching the machine:

- Prefer a private network (Tailscale or WireGuard) for levels 2 and 3 over public URLs.
- Keep a second independent route in case one provider is down, and a way to power-cycle or wake the machine.
- The app never depends on level 2 or 3 being open.

## Rule: Security of the daemon

`activeirld` runs with high privileges on the OBS machine, so a compromise of it is a compromise of the machine. Treat security as a first-class requirement.

- The API is a fixed list of named commands. Never add a way to run arbitrary commands, read or write arbitrary files, or pass arbitrary requests through to OBS.
- Use the least privilege that works. Run as the normal user unless a step truly needs admin, and put any such step in a small separate helper with its own narrow interface, so the network-facing code never holds admin rights.
- The Android app on the home network must be able to reach the daemon. Being on the home network grants nothing by itself: every device still authenticates with its own credential.
- From outside the home, reach it only over the private network (Tailscale). Never publish the daemon on a public URL or a public tunnel.
- Give every paired device its own revocable credential, not one shared token. Pairing codes are short-lived and single-use.
- Keep layers independent: a tunnel or VPN account being compromised must not by itself allow commands to run.
- Log every command with its device, rate limit and lock out failed attempts, and require explicit confirmation for destructive actions.
- Never commit, log or display secrets (tokens, OBS password, keys), and never show them on a live stream.
- Hard requirement, outbound: the privileged daemon only ever connects out to loopback (`127.0.0.1` and `::1`, which is where OBS is). It never dials another host or resolves a DNS name. Anything that needs the internet (Twitch, RTIRL, certificates, updates) runs in a separate unprivileged process or in the phone app, and the VPN client (Tailscale) is a separate process that reaches the daemon over loopback or the home network.
- Hard requirement, inbound: it listens on every loopback and private home-network address the machine has (RFC 1918 and IPv6 unique local), found at startup and checked again while running, so a new network address needs no restart. It never binds a public address or a wildcard (`0.0.0.0` or `::`), and it refuses a configuration that asks for one.
- Enforce both in code with one network package (literal IPs only, rejecting disallowed addresses) with a test, and with operating system firewall rules that block the daemon's outbound traffic except loopback and its inbound traffic except from the home network.

## Rule: Client access

- Fundamental requirement: the Android client must work from outside the home, both for the streamer, who is usually away from home while streaming, and for moderators. Tailscale is the assumed way to provide that access. If it cannot work for a streamer's phone, the answer is another private route, never dropping outside access.
- The clients are the Android app and the `activeirl` command line tool. A web or desktop client may come eventually; nothing is built for one now, and the protocol stays client-agnostic so one could be added.
- The daemon serves only its API, never web pages.
- Everything the Android app can do must also be doable with the `activeirl` command. It is a lightweight command line tool that only turns arguments into API commands, sends them to the daemon and prints the replies. It has no logic of its own, never talks to OBS or the system directly, and has no privileges beyond what the API grants.
- The command line tool is a paired device like any other: its own credential, role, signed commands and entries in the command log. Running it on the OBS machine over loopback earns no special trust, so a local process cannot control OBS just by being local.
- When a command is added to the API, it gets a matching subcommand in the same change. The command table in [`protocol/protocol.md`](protocol/protocol.md) is the source of truth for both clients.
- Moderators who need the app away from home are assumed to use Tailscale. The Tailscale client is a separate process that forwards their connections to the daemon over loopback (for example with `tailscale serve`), so the daemon never listens on the Tailscale address itself. Access rules limit a moderator to the daemon's port on the OBS machine and nothing else.
- Getting and renewing any certificate happens in a separate unprivileged process, never in the daemon, which only reads the certificate and key files.
- Credentials have roles. A moderator device gets stream-management commands only (scenes, sources, mute and similar), never restarting OBS, changing OBS settings or anything that leads to a shell or the desktop. Those stay with the owner's devices.
- Defense in depth: every command is signed by the device's own private key (an Android Keystore key in the app, a key file readable only by its owner for the command line tool) with a nonce and timestamp, and the daemon verifies the signature and rejects replays. A mistake in the private network's access rules or a compromised account there then cannot by itself run commands.

## Rule: Go programs use bonzai

- Both Go programs, `activeirld` (the daemon) and `activeirl` (the command line tool), are built with [bonzai](https://github.com/rwxrob/bonzai), the same framework as nomadirl: a root `*bonzai.Cmd` with subcommands, a hidden `help` command first in every `Cmds` slice, and `comp` completion.
- `main.go` only builds and runs the root command. All Go packages, subcommands included, live under `internal/` unless there is a specific reason to export one, so that no other project can depend on our code and we do not end up with external dependencies from other projects.
- There is one Go module, at the repository root, with `cmd/activeirld`, `cmd/activeirl` and `internal/`, so both programs share the protocol types.
- Prefer `go install` over `go build`.

## Rule: Dark mode only

- Everything with a screen is dark only, never light: the Android app and any other screen, overlay or page we build.
- Do not follow the system light or dark setting, and do not add a theme toggle.
- Android uses `darkColorScheme()` with light status and navigation bar icons. A web page, if one ever exists, sets `color-scheme: dark` and a dark background.

## Rule: Development environment

- Development happens while live: whenever OBS is running, assume it is streaming for real. Never send a command that changes the stream (scene changes, starting or stopping the stream or recording, muting, settings) unless the owner has asked for that exact action. Test against it with read-only commands only (`status`, `scene list`).
- `activeirld` runs in WSL2 and talks to OBS on the Windows side of the same machine over loopback (`ws://127.0.0.1:4455`), which works because WSL2 uses mirrored networking. The WebSocket server must be enabled in OBS, with a password.
- The owner enters secrets such as the OBS password into bonzai vars (`activeirld var set OBSPassword ...`). Never read OBS's own configuration files for secrets.

## Rule: Dependencies

- Keep third-party dependencies to a minimum, since the daemon is privileged. Adding a new one needs the owner's approval, and each must be worth its own dependencies, which count too.
- The OBS client stays hand-written in `internal/obs`. Do not adopt goobs or any other OBS library.
- Today the direct dependencies are `coder/websocket` and bonzai.

## Rule: Logs

- Both programs write a daily log: one file per program per day, named `<program>-YYYY-MM-DD.log` with the local date, in the `logs` folder next to the shared settings (on Linux and WSL, `~/.local/state/activeirl/logs/`). Files older than 14 days are deleted. See [`docs/development.md`](docs/development.md).
- When something goes wrong, read the log first. Do not ask the owner to paste terminal output that is already on disk.
- New code that does something worth knowing about logs it: `log.Printf` writes to the terminal and the file, `logfile.Logf` to the file only, and normal command output goes through `logfile.Out`. Wrap a command's `Do` with `logfile.Logged` so its start and its result are recorded.
- Never log a secret: no token, password, `Authorization` header or private key. A secret that must be shown goes to the terminal only, never through `logfile.Out` or `log`. `var set` is not wrapped on purpose, because its arguments can be secrets.
