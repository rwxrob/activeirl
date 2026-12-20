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
2. Store your settings yourself, in a bash shell. The two programs keep separate settings, so the token is set in both. The password is typed at a prompt, so it is not echoed on screen and does not end up in your shell history.

```sh
t=$(openssl rand -hex 32)
activeirld var set Token "$t"
activeirl var set Token "$t"
unset t
read -rsp 'OBS WebSocket password: ' p; echo
activeirld var set OBSPassword "$p"
unset p
activeirld              # runs "serve", in the foreground
```

   Keep in mind what this does and does not protect. The history holds only the variable names, never the values. But `var set` takes the value as an argument, so it is visible in the process list for the instant the command runs, to other programs running as you. The settings file itself is plain text that only your user can read. Never type a secret directly into a command line, because that is saved in your history.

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

## Where things are

- [`README.md`](../README.md) has the overview of the pieces.
- [`protocol/protocol.md`](../protocol/protocol.md) is the contract between the daemon and its clients.
- [`AGENTS.md`](../AGENTS.md) has the project rules.
