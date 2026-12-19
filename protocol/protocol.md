# ActiveIRL protocol

This is the contract between `activeirld` and its clients (the PWA and the Android app). The Go types live in `daemon/internal/protocol`. Every message type has a sample in `examples/`, and the Go test parses all of them.

## Transport

WebSocket at `/ws` carrying JSON text frames. Authentication is a bearer token. Native clients send `Authorization: Bearer <token>`. Browsers cannot set that header on a WebSocket, so a browser-friendly method is still to be decided.

## Envelope

Every frame is `{"id"?, "type", "data"?, "error"?}`. A client command carries an `id`. The daemon answers with `type: "result"` and the same `id`, and sets `error` on failure. Events pushed by the daemon have no `id`.

## Commands (client to daemon)

| type | data | OBS request |
|------|------|-------------|
| `scene.list` | none | GetSceneList |
| `scene.set` | `{"name"}` | SetCurrentProgramScene |
| `stream.start` | none | StartStream |
| `stream.stop` | none | StopStream |
| `record.start` | none | StartRecord |
| `record.stop` | none | StopRecord |
| `input.mute` | `{"input","muted"}` | SetInputMute |
| `status` | none | GetStreamStatus |

## Events (daemon to client)

`event.stream`, `event.scene`, `event.chat` and `event.alert` are defined as names. Only the `event.stream` payload has a sample so far. The daemon does not push any events yet.

## Versioning

A protocol version in the handshake is planned so clients can detect a mismatched daemon. It is not implemented yet.
