// Package protocol defines the JSON messages exchanged between the
// ActiveIRL Android app and the activeirld service over WebSocket.
package protocol

import "encoding/json"

// Message is the envelope for every frame in either direction.
//
//	app -> service: {"id":"1","type":"scene.set","data":{"name":"BRB"}}
//	service -> app: {"id":"1","type":"result","data":{}}            (reply)
//	service -> app: {"type":"event.stream","data":{"active":true}}  (push)
type Message struct {
	ID    string          `json:"id,omitempty"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

// Command types (app -> service).
const (
	CmdSceneList   = "scene.list"
	CmdSceneSet    = "scene.set"
	CmdStreamStart = "stream.start"
	CmdStreamStop  = "stream.stop"
	CmdRecordStart = "record.start"
	CmdRecordStop  = "record.stop"
	CmdInputMute   = "input.mute"
	CmdStatus      = "status"
)

// Reply and push types (service -> app).
const (
	TypeResult      = "result"
	TypeEventStream = "event.stream"
	TypeEventScene  = "event.scene"
	TypeEventChat   = "event.chat"
	TypeEventAlert  = "event.alert"
)

type SceneSetRequest struct {
	Name string `json:"name"`
}

type InputMuteRequest struct {
	Input string `json:"input"`
	Muted bool   `json:"muted"`
}

type Status struct {
	Streaming    bool   `json:"streaming"`
	Recording    bool   `json:"recording"`
	CurrentScene string `json:"currentScene"`
}
