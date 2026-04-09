package main

import "testing"

const ssFixture = `tcp   LISTEN 0      128          0.0.0.0:22         0.0.0.0:*    users:(("sshd",pid=123,fd=3))
tcp   LISTEN 0      128             [::]:22            [::]:*    users:(("sshd",pid=123,fd=4))
udp   UNCONN 0      0            0.0.0.0:68         0.0.0.0:*    users:(("dhclient",pid=456,fd=7))
tcp   LISTEN 0      4096       127.0.0.1:3000       0.0.0.0:*
`

func TestParseSS(t *testing.T) {
	ports, err := parseSS(ssFixture)
	if err != nil {
		t.Fatalf("parseSS err: %v", err)
	}
	if len(ports) != 4 {
		t.Fatalf("want 4 ports, got %d: %+v", len(ports), ports)
	}

	cases := []struct {
		proto   string
		port    int
		pid     int
		process string
	}{
		{"tcp", 22, 123, "sshd"},
		{"tcp", 22, 123, "sshd"},
		{"udp", 68, 456, "dhclient"},
		{"tcp", 3000, 0, "?"},
	}
	for i, c := range cases {
		p := ports[i]
		if p.Proto != c.proto || p.Port != c.port || p.PID != c.pid || p.Process != c.process {
			t.Errorf("row %d mismatch: got %+v, want %+v", i, p, c)
		}
	}
}

const lsofFixture = `COMMAND     PID USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME
nginx      1234 alice    6u  IPv4 0x123456             0t0  TCP *:8080 (LISTEN)
node       2222 bob      7u  IPv4 0xabcdef             0t0  TCP 127.0.0.1:3000 (LISTEN)
`

func TestParseLsof(t *testing.T) {
	ports, err := parseLsof(lsofFixture)
	if err != nil {
		t.Fatalf("parseLsof err: %v", err)
	}
	if len(ports) != 2 {
		t.Fatalf("want 2, got %d: %+v", len(ports), ports)
	}
	if ports[0].Process != "nginx" || ports[0].Port != 8080 || ports[0].PID != 1234 {
		t.Errorf("row 0 mismatch: %+v", ports[0])
	}
	if ports[1].Process != "node" || ports[1].Port != 3000 || ports[1].Addr != "127.0.0.1" {
		t.Errorf("row 1 mismatch: %+v", ports[1])
	}
}

func TestPortMatches(t *testing.T) {
	p := Port{Proto: "tcp", Port: 3000, Process: "node"}
	cases := map[string]bool{
		"":       true,
		"node":   true,
		"NODE":   true,
		"300":    true,
		"nginx":  false,
		"8080":   false,
	}
	for q, want := range cases {
		if got := p.Matches(q); got != want {
			t.Errorf("Matches(%q)=%v, want %v", q, got, want)
		}
	}
}

func TestSplitHostPort(t *testing.T) {
	cases := []struct {
		in   string
		host string
		port int
		ok   bool
	}{
		{"0.0.0.0:22", "0.0.0.0", 22, true},
		{"[::]:443", "*", 443, true},
		{"*:8080", "*", 8080, true},
		{"127.0.0.1:3000", "127.0.0.1", 3000, true},
		{"garbage", "", 0, false},
	}
	for _, c := range cases {
		h, p, ok := splitHostPort(c.in)
		if h != c.host || p != c.port || ok != c.ok {
			t.Errorf("splitHostPort(%q)=(%q,%d,%v), want (%q,%d,%v)", c.in, h, p, ok, c.host, c.port, c.ok)
		}
	}
}
