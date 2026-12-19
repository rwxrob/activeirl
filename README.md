# ActiveIRL

One tool for IRL streaming, replacing a pile of separate ones. It controls OBS on the streaming machine from an Android phone.

## Architecture

```
Android app (Kotlin)  --WebSocket/JSON, bearer token-->  activeirld (Go)  --obs-websocket v5-->  OBS
                                                         (runs on the OBS machine)
```

- `daemon/` is `activeirld`, a Go service that runs next to OBS. It holds the obs-websocket connection and exposes an authenticated WebSocket API at `/ws`. The wire format is in `daemon/internal/protocol`.
- `protocol/` is the contract shared by all clients, with sample messages that the Go tests parse.
- `android/` is the Kotlin Android app (not yet created). The PWA will be embedded in the daemon and served at `/admin` (not yet created).

## Milestone 1

- OBS control: scenes, stream and record start/stop, and input mute.
- Chat and alerts: Twitch chat and events pushed to the app.

## Running the service

```sh
cd daemon
ACTIVEIRL_TOKEN=secret OBS_PASSWORD=... go run ./cmd/activeirld
```

Enable the WebSocket server in OBS (Tools → WebSocket Server Settings, default port 4455). Only expose `activeirld` through a TLS tunnel or reverse proxy, never as plain HTTP on the open internet.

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
