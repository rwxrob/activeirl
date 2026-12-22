# Development

How to build ActiveIRL and try it. Everything for Android development is in this repository, so nothing outside it is needed.

## The Go programs

The daemon (`activeirld`) and the command line tool (`activeirl`) are one Go module at the root of the repository. You need a recent Go.

```sh
go install ./cmd/activeirld ./cmd/activeirl
go test ./...
```

## Trying them against OBS

Development is assumed to happen while OBS is live, so be careful what you send it. The rules are in [`AGENTS.md`](../AGENTS.md); in short, test with the read-only commands (`status` and `scene list`) unless you mean to change the stream.

1. In OBS, open Tools, then WebSocket Server Settings, and enable the server with a password. The default port is 4455.
2. Run the setup once. It checks that OBS is listening, asks for the OBS password (typed hidden, never echoed or saved in your shell history), tests it with a read-only request, makes the token, and saves both in the settings file shared by the daemon and the `activeirl` command. Neither secret is printed or passed as a command line argument. It is safe to run again.

```sh
activeirld setup
activeirld              # runs "serve", in the foreground
```

   To pair a device, `activeirld setup token` shows the token after asking whether your screen is private, and `activeirld setup rotate` replaces it.

3. In another terminal:

```sh
activeirl status
activeirl scene list
```

The daemon only connects out to loopback, so it must run on the same machine as OBS. Under WSL2 that works with mirrored networking, which makes `127.0.0.1` reach the Windows side. WSL2 is only a development convenience; the daemon is meant to run natively on Windows.

## The Android app

The scripts in [`dev/`](../dev/) set up and run the Android tools on Ubuntu, Debian or WSL2. On macOS or Windows, install [Android Studio](https://developer.android.com/studio) instead, which brings its own emulator, and open the `android` folder.

```sh
dev/install-android    # once: JDK 21, the Android SDK, a KVM emulator, a virtual phone, Android Studio
dev/phoneemu           # start the virtual phone
android/run            # build, install and start the debug app on it
dev/studio android     # or open the project in Android Studio
```

- **What the installer does:** It asks you to accept Google's license terms, installs a few libraries with `apt`, adds you to the `kvm` group, and puts everything else under `~/.local/share`. It writes `~/.config/activeirl/android-env`, which the other scripts load for you. It is safe to run again.
- **After the first run:** The `kvm` group applies to new logins. Under WSL2, close every terminal and run `wsl --shutdown` from Windows. Until then the emulator cannot use hardware acceleration.
- **The debug build** installs as `gg.rwx.activeirl.debug`, beside any release build, and may use plain `ws://`. In the emulator `10.0.2.2` is the computer running it, so the default daemon URL is `ws://10.0.2.2:8750/ws`.
- **Generated files:** `.gradle`, `build` and `local.properties` are created by Gradle and Android Studio and never committed. The build needs either `local.properties` or the `ANDROID_HOME` variable, which the environment file sets.
- **Resizing the emulator** is done by dragging its window. The emulator does not remember a size you drag it to.

## Logs

Both programs keep a log, so what happened is on disk and nobody has to paste terminal output. There is one file per program per day, named `activeirld-2026-12-22.log` or `activeirl-2026-12-22.log` after the local date, in `~/.local/state/activeirl/logs/`. Files older than 14 days are deleted, and only your user can read them.

- **The daemon** logs where it listens, the connection to OBS, each client that connects or is turned away (never the token), and every command with its result.
- **`activeirl`** logs each command it sends and how it ended, and **`activeirld setup`** logs its steps.
- **Never in a log:** a token, a password or an `Authorization` header. Showing the token with `activeirld setup token` goes to the terminal only.
- **To look:** `tail -f ~/.local/state/activeirl/logs/activeirld-$(date +%F).log`. When asking an agent for help, tell it to read the log.

## Where things are

- [`README.md`](../README.md) has the overview of the pieces.
- [`protocol/protocol.md`](../protocol/protocol.md) is the contract between the daemon and its clients.
- [`AGENTS.md`](../AGENTS.md) has the project rules.
