# ActiveIRL

One tool for IRL streaming, replacing a pile of separate ones. It controls OBS on the streaming machine from an Android phone.

## Architecture

```
Android app (Kotlin)  --WebSocket/JSON, bearer token-->  activeirld (Go)  --obs-websocket v5-->  OBS
                                                         (runs on the OBS machine)
```

- `cmd/activeirld` is the daemon, a Go service that runs next to OBS. It holds the obs-websocket connection and exposes an authenticated WebSocket API at `/ws`. The wire format is in `internal/protocol`.
- `cmd/activeirl` is a thin command line client for the same API. Both programs are built with bonzai, in one Go module at the repository root, with all packages under `internal/`.
- [`protocol/`](protocol/) is the contract shared by all clients, with sample messages that the Go tests parse.
- `android/` is the Kotlin Android app (Jetpack Compose). For now it is one screen that connects to the daemon and shows raw messages. A web or desktop client may come eventually.

## Milestone 1

- OBS control: scenes, stream and record start/stop, and input mute.
- Chat and alerts: Twitch chat and events pushed to the app.

## Running the service

```sh
go install ./cmd/activeirld ./cmd/activeirl
ACTIVEIRL_TOKEN=secret OBS_PASSWORD=... activeirld      # runs "serve"
ACTIVEIRL_TOKEN=secret activeirl scene list             # from another terminal
```

Enable the WebSocket server in OBS (Tools → WebSocket Server Settings, default port 4455). The daemon only connects out to loopback and only listens on loopback or private home-network addresses, and it refuses any other address.

## Status

Scaffolded:

- The OBS client.
- The command bridge for the OBS control commands.
- Bearer-token auth.

Not done yet:

- Pushing OBS events to the app.
- Chat and alerts.
- Running as an admin or system service.
- The Android app.

## Android development

Needs the toolchain from the dotfiles repo (`install/ubuntu/install-android-dev`): JDK 21, the Android SDK and a KVM-accelerated emulator.

```sh
phoneemu        # start the virtual phone
android/run     # build, install and start the debug app on it
studio android  # or open the project in Android Studio
```

The debug build installs as `gg.rwx.activeirl.debug`, beside any release build, and may use plain `ws://`. In the emulator `10.0.2.2` is the computer, so the default daemon URL is `ws://10.0.2.2:8750/ws`.
