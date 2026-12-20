package netguard

import "testing"

func TestCheckListen(t *testing.T) {
	ok := []string{"127.0.0.1:8750", "[::1]:8750", "192.168.1.50:8750", "10.0.0.2:1", "[fd00::1]:8750", "[fe80::1]:8750"}
	bad := []string{"0.0.0.0:8750", "[::]:8750", "8.8.8.8:8750", "localhost:8750", "example.com:80", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:99999"}
	for _, a := range ok {
		if err := CheckListen(a); err != nil {
			t.Errorf("CheckListen(%q) = %v, want nil", a, err)
		}
	}
	for _, a := range bad {
		if err := CheckListen(a); err == nil {
			t.Errorf("CheckListen(%q) = nil, want error", a)
		}
	}
}

func TestCheckDial(t *testing.T) {
	ok := []string{"127.0.0.1:4455", "[::1]:4455", "127.1.2.3:80"}
	bad := []string{"192.168.1.50:4455", "8.8.8.8:80", "localhost:4455", "0.0.0.0:4455", "obs.local:4455"}
	for _, a := range ok {
		if err := CheckDial(a); err != nil {
			t.Errorf("CheckDial(%q) = %v, want nil", a, err)
		}
	}
	for _, a := range bad {
		if err := CheckDial(a); err == nil {
			t.Errorf("CheckDial(%q) = nil, want error", a)
		}
	}
}

func TestCheckDialURL(t *testing.T) {
	if err := CheckDialURL("ws://127.0.0.1:4455"); err != nil {
		t.Error(err)
	}
	if err := CheckDialURL("ws://127.0.0.1"); err != nil {
		t.Error(err)
	}
	for _, u := range []string{"ws://192.168.1.5:4455", "ws://obs.example.com:4455", "ws://localhost:4455"} {
		if err := CheckDialURL(u); err == nil {
			t.Errorf("CheckDialURL(%q) = nil, want error", u)
		}
	}
}
