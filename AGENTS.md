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

## Rule: Remote access to the OBS machine

An IRL streamer must always be able to fix a serious failure while away from home. Access comes in three levels, and each level exists so the next one is rarely needed.

1. **The Android app (and PWA) through `activeirld`, for everything about the live stream.**
   - This includes seeing OBS (a live preview of the program output and audio levels, not just status), managing it (scenes, sources, outputs, settings) and restarting it, all the way to a full restart of OBS itself.
   - The daemon runs with the permissions needed to stop, start and supervise OBS, and it keeps running when OBS crashes or hangs.
   - Restarting OBS during a live stream is allowed because it is what you do when OBS is broken. It asks for explicit confirmation first, since it ends the stream.
   - Starting OBS must not stop at a prompt that needs someone at the screen (for example the crash recovery dialog).
2. **A shell on the machine, for debugging the daemon and the system.** This does not depend on `activeirld` working.
3. **Full desktop access, as if sitting in front of the machine. Rare, for extreme cases only.** If a problem needs the desktop, treat that as a gap and work to close it at level 1.

Reaching the machine:

- Prefer a private network (Tailscale or WireGuard) for levels 2 and 3 over public URLs.
- Keep a second independent route in case one provider is down, and a way to power-cycle or wake the machine.
- The app and the PWA never depend on level 2 or 3 being open.

## Rule: Security of the daemon

`activeirld` runs with high privileges on the OBS machine, so a compromise of it is a compromise of the machine. Treat security as a first-class requirement.

- The API is a fixed list of named commands. Never add a way to run arbitrary commands, read or write arbitrary files, or pass arbitrary requests through to OBS.
- Use the least privilege that works. Run as the normal user unless a step truly needs admin, and put any such step in a small separate helper with its own narrow interface, so the network-facing code never holds admin rights.
- Any computer on the home network must be able to reach the daemon through the PWA or the Android app. Being on the home network grants nothing by itself: every device still authenticates with its own credential.
- From outside the home, reach it only over the private network (Tailscale). Never publish the daemon or the PWA on a public URL or a public tunnel.
- Give every paired device its own revocable credential, not one shared token. Pairing codes are short-lived and single-use.
- Keep layers independent: a tunnel or VPN account being compromised must not by itself allow commands to run.
- Log every command with its device, rate limit and lock out failed attempts, and require explicit confirmation for destructive actions.
- Never commit, log or display secrets (tokens, OBS password, keys), and never show them on a live stream.
- Hard requirement, outbound: the privileged daemon only ever connects out to loopback (`127.0.0.1` and `::1`, which is where OBS is). It never dials another host or resolves a DNS name. Anything that needs the internet (Twitch, RTIRL, certificates, updates) runs in a separate unprivileged process or in the phone app, and the VPN client (Tailscale) is a separate process that reaches the daemon over loopback or the home network.
- Hard requirement, inbound: it listens only on loopback and on the machine's private home-network addresses (RFC 1918 and IPv6 unique local or link-local). It never binds a public address or a wildcard (`0.0.0.0` or `::`), and it refuses a configuration that does.
- Enforce both in code with one network package (literal IPs only, rejecting disallowed addresses) with a test, and with operating system firewall rules that block the daemon's outbound traffic except loopback and its inbound traffic except from the home network.

## Rule: Browser access

- The PWA is never published to the internet: no public URL and no public tunnel. It is reachable only from the home network and over the private network (Tailscale). A moderator who needs it is given access to the private network, limited by access rules to the daemon's HTTPS port on the OBS machine and nothing else.
- The PWA is always served over HTTPS, on the home network too, because it needs a secure context (installing it, the service worker, geolocation and Web Crypto). Plain HTTP is never offered.
- The certificate must be trusted by browsers with no manual steps, on an iPhone too.
- Getting and renewing certificates happens in a separate unprivileged process, never in the daemon, which only reads the certificate and key files.
- Credentials have roles. A moderator device gets stream-management commands only (scenes, sources, mute and similar), never restarting OBS, changing OBS settings or anything that leads to a shell or the desktop. Those stay with the owner's devices.
- Defense in depth: every command is signed by the device's own key (a non-extractable Web Crypto key in the PWA, an Android Keystore key in the app) with a nonce and timestamp, and the daemon verifies the signature and rejects replays. A mistake in the private network's access rules or a compromised account there then cannot by itself run commands.
