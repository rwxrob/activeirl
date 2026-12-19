package protocol

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestExamples parses every shared example in /protocol/examples so the
// Go types stay in step with the contract the PWA and Android app use.
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("../../../protocol/examples/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples found: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m Message
		if err := json.Unmarshal(b, &m); err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if m.Type == "" {
			t.Errorf("%s: missing type", f)
		}
		switch m.Type {
		case CmdSceneSet:
			var r SceneSetRequest
			if err := json.Unmarshal(m.Data, &r); err != nil || r.Name == "" {
				t.Errorf("%s: bad scene.set data", f)
			}
		case CmdInputMute:
			var r InputMuteRequest
			if err := json.Unmarshal(m.Data, &r); err != nil || r.Input == "" {
				t.Errorf("%s: bad input.mute data", f)
			}
		case TypeEventStream:
			var s Status
			if err := json.Unmarshal(m.Data, &s); err != nil {
				t.Errorf("%s: bad event.stream data", f)
			}
		}
	}
}
