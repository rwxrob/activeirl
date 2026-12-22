# Development FAQ

Design questions that came up while building ActiveIRL, and how they were resolved. Each answer says whether it is decided, planned or still open. The rules themselves are in [`AGENTS.md`](../AGENTS.md); this page records the reasons.

## Architecture

### What are the pieces?

Decided. There are four pieces, and they all talk through the daemon:

- **OBS:** Runs on the streamer's machine, with its WebSocket server (obs-websocket v5) enabled.
- **`activeirld`:** The Go daemon on the same machine. It connects to OBS and serves the API to the clients.
- **The Android app:** A client for phones and tablets, including the second-screen console.
- **`activeirl`:** A client for the command line, doing everything the app can do.

The clients and the daemon exchange JSON over a WebSocket. The message format is in [`protocol/protocol.md`](../protocol/protocol.md). Remote moderators add one more piece outside our code: the Tailscale client, which forwards their connections to the daemon.

### Why is the app Android only, and what happened to the PWA?

Decided. The PWA was dropped. One native client means one UI to build and test, no web pages served by a privileged daemon, and no need for a certificate that browsers trust on the home network. The app can use keys held in the Android Keystore. The costs are that moderators need an Android phone, and iPhones and ordinary computers have no client. A web or desktop client may come eventually, and the protocol stays client-agnostic so one could be added. Compose Multiplatform could share code with a desktop client, but nothing is planned.

### Why an Android second screen instead of a Stream Deck?

Planned, in [`docs/android-console.md`](android-console.md). The streamer works on one monitor and needs a second screen for chat anyway. Any Android device can be that screen, a phone, a tablet or both, running the same app to show chat, a preview, meters and large buttons. It gives up physical keys and the ability to launch other programs, because the daemon only accepts a fixed list of named commands. Macros are fixed sequences of allowed commands.

### What is the `activeirl` command for?

Decided. Everything the app can do must also be doable from a terminal. It is a thin client that turns arguments into API commands and prints the replies, with no logic of its own. It is a paired device like any other and earns no special trust for running on the OBS machine.

### Why does the daemon get no internet access?

Decided. It runs with high privileges, so it only connects out to loopback, where OBS is. Anything that needs the internet runs in a separate unprivileged process or in the phone app. That is why the tablet reads Twitch chat itself instead of asking the daemon.

### What can the daemon listen on?

Decided and built. Every loopback and private home-network address the machine has, found at startup and checked again every 30 seconds. Never a wildcard and never a public address. `netguard` enforces it with tests.

## Remote access and trust

### Does the Android client have to work away from home?

Decided, and fundamental. The streamer is usually outside the home while streaming, so the app has to work from anywhere, and moderators need it from wherever they are. Tailscale is the assumed way to provide that. Two things follow from it:

- **The streamer's phone runs Tailscale too.** Android allows one VPN at a time, so this must be tested alongside whatever streaming or bonding app is used on that phone. If they conflict, the answer is another private route, never giving up outside access. This is still open.
- **The app has to cope with changing networks.** Moving between cellular and Wi-Fi, losing signal and coming back should reconnect on its own, and the app should say clearly when it is disconnected.

### How do people reach it from outside the home?

Decided. Over Tailscale only. The daemon is never published on a public URL or through a public tunnel. The Tailscale client is a separate process that forwards to the daemon over loopback (for example with `tailscale serve`), so the daemon never listens on the Tailscale address itself.

### Why not a Cloudflare tunnel or a nip.io name like Nomad IRL?

Decided against. Both put a privileged daemon's login page on the public internet, and a tunnel provider can read the traffic it carries. Nomad IRL's direct HTTPS mode would also mean the daemon opens public ports and talks to Let's Encrypt, which breaks the network rules.

### What can a moderator do?

Decided, in [`docs/trust-and-moderators.md`](trust-and-moderators.md). There are four trust levels: Twitch moderator, stream manager (the app), network helper (full Tailscale access) and physical helper (access to the hardware). Moderator credentials only get stream-management commands and can never restart OBS or change its settings. Levels 3 and 4 are not limited by the software at all.

### Why sign every command?

Planned. As defense in depth, so that a mistake in the private network's access rules or a compromised account there cannot by itself run commands. Each device has its own key (Android Keystore in the app, a key file for the command line tool).

### Is the token per device yet?

Not yet. The app and the command line tool use one shared bearer token for now. Per-device credentials with revocation are required by the rules and not built.

### What about encryption on the home network?

Open. The daemon serves plain WebSocket. Over Tailscale the traffic is encrypted by Tailscale, but on the home network it is cleartext. Pinned TLS between the app and the daemon is an option, and a native app can do it without a certificate from a public authority.

## Platform and development

### Do streamers need WSL2?

Decided: no. WSL2 is a convenience for development. The daemon must run natively on Windows. Both programs build for Windows and macOS. WSL2 would need mirrored networking for loopback to reach OBS, makes restarting OBS awkward, and adds another operating system under a privileged daemon.

### How is development done?

Decided. `activeirld` runs in WSL2 and talks to OBS on the Windows side over loopback, with development always treated as live: only read-only commands (`status`, `scene list`) are sent to OBS unless the owner asks for a specific change. The owner enters secrets into bonzai vars, and nobody reads OBS's own configuration for them.

### How do I try the Android app without the store?

Decided. The Android toolchain and a KVM-accelerated emulator are installed by `install/ubuntu/install-android-dev` in the dotfiles repo. `phoneemu` starts the virtual phone, `studio` starts Android Studio, and `android/run` builds, installs and starts the debug app. In the emulator `10.0.2.2` is the computer. The debug build installs as `gg.rwx.activeirl.debug` beside any release build, and only the debug build may use plain `ws://`.

### What are `.gradle`, `build` and `local.properties`?

Generated files that are never committed. `.gradle` and `build` are caches and output that Gradle rebuilds. `local.properties` holds the SDK path, and the build needs either it or the `ANDROID_HOME` environment variable. The wrapper (`gradlew`, `gradle/wrapper`) and the `*.gradle.kts` files are the project and are committed.

### How will a non-technical streamer set it up?

Built. `activeirld setup`, in the daemon and not in the thin `activeirl` tool, checks that OBS is listening, takes the OBS password with hidden input, tests it with a read-only request, makes the token and saves both in a settings file that the daemon and the `activeirl` command share. It never prints a secret or passes one as a command line argument, never changes the stream, and can be run again safely. `activeirld setup token` shows the token for pairing a device after asking whether the screen is private, and `activeirld setup rotate` replaces it. Still to do: autostart and firewall rules (they need admin rights and would be separate steps), pairing with a QR code once per-device credentials exist, and offering to read the password from OBS's own settings if the owner agrees.

### What does the Android app distribution cost?

One $25 Play Console account covers Play and sideloaded APKs, and Google's developer verification for sideloaded apps applies globally from 2027. The package name `gg.rwx.activeirl` is a guess and is permanent once published.

## Operations

### What does restarting OBS look like when it gets stuck?

Planned. Nothing here is built, and the command is not in the protocol table yet. The restart itself is required by the rules, and the steps below are the intended flow, with proposals marked.

1. **You notice:** The preview on the second screen freezes, the audio meters go flat, or the app reports that OBS has stopped answering.
2. **Try the gentle things first:** A read-only status check and a scene switch. If neither gets a reply within the timeout, OBS is stuck.
3. **Tap Restart OBS** in the app. It warns that this ends the stream and asks for a fingerprint or PIN. A moderator never sees this button.
4. **The daemon does the work:** It asks OBS to exit, waits a few seconds, and ends the process if it is still running. Then it starts OBS again in a way that does not stop at the crash recovery prompt (probably a launch option; the exact one is unverified), and connects to its WebSocket server again.
5. **The app shows progress:** Stopping, starting, connected, scenes loaded.
6. **Going live again is a separate tap** (proposed), so a restart never starts a stream by itself.
7. **From a terminal** it would be something like `activeirl obs restart` (name not decided).
8. **Every step is logged** with the device that asked for it.

If the daemon itself cannot restart OBS, the next step is a shell on the machine, and then the desktop. The rules say a problem that needs the desktop is a gap to close in the app.

### How do I find out what happened?

Built. Both programs write a daily log, so the answer is on disk and nobody has to paste terminal output. See [`docs/development.md`](development.md) for where the files are and what goes in them. The rule for agents is to read the log first, and the rule for code is that nothing secret is ever logged. A secret that has to be shown, such as the token from `activeirld setup token`, goes to the terminal only.

### Will the daemon run as a system service?

Required eventually, not built (issue 15). After a reboot the daemon must come back by itself on Windows, Linux and macOS. The design points to settle first:

- **OBS needs a desktop.** OBS is a GUI program, so it only runs once someone is logged in. Recovery after a power cut means the machine logs in automatically, OBS starts, and the daemon can start and restart OBS inside that user session. A Windows service runs in a separate session and cannot do that on its own.
- **It runs as the streamer, not as an administrator,** following the least-privilege rule. Administrator rights are needed once, to install it and to add the firewall rules.
- **Settings and logs live in the user's state folder.** A service running as a different account would not find the token and password that `activeirld setup` saved, so the service has to run as the user who ran setup, or the location has to be explicit and shared.
- **Each system has its own mechanism:** a service or a scheduled task at logon on Windows, a systemd unit on Linux, launchd on macOS. A service library would be a new dependency, which needs the owner's approval; without one, each is written by hand.

Until then, start the daemon yourself in a terminal.

### What happens when the power goes out?

Required eventually, not built (issue 17). The goal is that a power cut ends with OBS and the machine shut down cleanly, so recordings are finalized and OBS does not show its "OBS crashed" window, which blocks it from starting again when the power returns.

- **The signal** comes from the UPS, read locally: Network UPS Tools or apcupsd, which each run a local server, or the operating system's own battery status. The daemon only connects to loopback, so a UPS on another machine needs a separate unprivileged process to relay it.
- **The sequence** (proposed): a warning in the app, then stop the stream, stop recording so the file is finalized, close OBS cleanly and shut the system down, triggered by a set time on battery or by a low battery signal. Which steps are automatic is open.
- **Closing OBS cleanly** probably has to go through the operating system, because obs-websocket has no request to quit OBS, as far as I know. Whether OBS then exits without any prompt is unverified.
- **The crash window has a second fix.** OBS asks about an unclean exit on the next start, and a launch option, probably `--disable-shutdown-check`, should skip that. It would also help after an unplanned power loss where no signal ever came. This is unverified for the installed OBS version, and the rules already say starting OBS must not stop at a prompt.
- **When the power returns,** the machine must turn itself on (a firmware setting), log in automatically, and start the daemon, which starts OBS. The stream does not go live again by itself.

## Code

### Why one Go module

### Why one Go module with everything under `internal/`?

Decided. The daemon and the command line tool share the protocol types, and a single module at the root allows that. Keeping packages under `internal/` stops other projects from depending on our code, so we do not collect external dependencies from them.

### Why bonzai?

Decided. Both programs use bonzai like Nomad IRL: a root command with subcommands, a hidden `help` command and completion.

### Why is the OBS client hand-written and why not goobs?

Decided. The client is under 200 lines and covers what we need. goobs would add six direct dependencies to a privileged daemon, including a second WebSocket library, and its typed API would make it too easy to add requests casually. New dependencies need the owner's approval.

## Process

### Why no slashes in branch names, and why squash only?

Decided. Branches are stored as paths, so `feat` and `feat/x` cannot coexist, and slashes complicate names elsewhere. Every change goes through a pull request and `main` is protected. The repository allows squash merging only, with the pull request title as the commit title.

### What is still open?

- Whether the daemon supervises SRT ingest or leaves it out of the first version.
- Encryption on the home network.
- Which devices to recommend for the second screen, and a setup checklist (issue 3).
- Running the daemon as a system service on all three systems (issue 15).
- Shutting down cleanly on a UPS signal, and starting OBS without the crash prompt (issue 17).
- Per-device credentials, signed commands, the command log and rate limits.
- Event push, the preview, audio meters and restarting OBS from the app.
- A fake OBS mode for testing without a live stream.
