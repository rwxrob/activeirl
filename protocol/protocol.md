# ActiveIRL protocol

This is the contract between `activeirld` and its clients (the Android app and the `activeirl` command line tool). The Go types live in `internal/protocol`. Every message type has a sample in [`examples/`](examples/), and the Go test parses all of them.

## Transport

WebSocket at `/ws` carrying JSON text frames. Authentication is a bearer token. Native clients send `Authorization: Bearer <token>`.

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

## Signed commands (planned)

The daemon is reached only from the home network and over the private network (Tailscale), never through a public URL. Every command is still signed by the sending device, as defense in depth: a mistake in the private network's access rules, or a compromised account there, must not by itself run commands. This is a design note; none of it is implemented yet.

- Each paired device has its own key pair. The Android app uses an Android Keystore key, and the command line tool uses a key file readable only by its owner. The daemon stores only the public key of each device.
- A signed command carries the device ID, a nonce and a timestamp. The daemon verifies the signature over the whole message, rejects a nonce it has already seen and a timestamp outside a short window, and then checks the device's role against the command.

## Command line client

The `activeirl` command is a thin client for the same API the Android app uses, so anything the app can do can be scripted or done from a terminal. It only turns arguments into the commands in the table above, sends them over the WebSocket and prints the replies. It has no logic of its own and no access to OBS or the system except through the daemon. It is a paired device like any other, with its own credential, role and signed commands, and the daemon gives it no special trust for connecting over loopback. This is a design note; the command line tool does not exist yet.
