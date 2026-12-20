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
activeirld setup        # once: connects to OBS and stores the settings
activeirld              # runs "serve"
activeirl scene list    # from another terminal
```

Enable the WebSocket server in OBS first (Tools → WebSocket Server Settings, default port 4455); setup asks for its password. The daemon only connects out to loopback and only listens on loopback or private home-network addresses, and it refuses any other address. See [`docs/development.md`](docs/development.md).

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

The toolchain (JDK 21, the Android SDK and a KVM-accelerated emulator) is set up by a script in this repository.

```sh
dev/install-android   # once
dev/phoneemu          # start the virtual phone
android/run           # build, install and start the debug app on it
```

See [`docs/development.md`](docs/development.md) for the details, including macOS and Windows.
