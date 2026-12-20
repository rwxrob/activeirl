package netguard

import (
	"net"
	"testing"
)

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

func TestPrivateAddrs(t *testing.T) {
	var addrs []net.Addr
	for _, s := range []string{
		"127.0.0.1/8", "::1/128", "192.168.1.50/24", "10.0.0.7/8", "172.16.3.4/12",
		"fd00::5/64", "fe80::1/64", "100.101.102.103/32", "8.8.8.8/24", "169.254.1.1/16", "0.0.0.0/0",
	} {
		ip, n, err := net.ParseCIDR(s)
		if err != nil {
			t.Fatal(err)
		}
		n.IP = ip
		addrs = append(addrs, n)
	}
	got := PrivateAddrs(addrs)
	want := map[string]bool{"127.0.0.1": true, "::1": true, "192.168.1.50": true, "10.0.0.7": true, "172.16.3.4": true, "fd00::5": true}
	if len(got) != len(want) {
		t.Fatalf("PrivateAddrs = %v, want %d addresses", got, len(want))
	}
	for _, ip := range got {
		if !want[ip.String()] {
			t.Errorf("unexpected address %s", ip)
		}
	}
}

func TestResolveListen(t *testing.T) {
	got, err := ResolveListen("127.0.0.1:8750")
	if err != nil || len(got) != 1 || got[0] != "127.0.0.1:8750" {
		t.Errorf("explicit address: %v %v", got, err)
	}
	for _, bad := range []string{"0.0.0.0:8750", "8.8.8.8:8750", "private:0", "private:x", "private"} {
		if _, err := ResolveListen(bad); err == nil {
			t.Errorf("ResolveListen(%q) = nil error, want error", bad)
		}
	}
	got, err = ResolveListen("private:8750")
	if err != nil {
		t.Fatal(err) // every machine has a loopback address
	}
	for _, a := range got {
		if err := CheckListen(a); err != nil {
			t.Errorf("resolved %q fails CheckListen: %v", a, err)
		}
	}
}
