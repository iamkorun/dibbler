package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// Port represents a listening port entry.
type Port struct {
	Proto   string // tcp, udp
	Port    int
	Addr    string // local address
	PID     int    // 0 if unknown
	Process string // "?" if unknown
}

// String returns a short display line.
func (p Port) String() string {
	pid := "?"
	if p.PID > 0 {
		pid = strconv.Itoa(p.PID)
	}
	return fmt.Sprintf("%-4s %-5d  %-20s  %6s  %s", p.Proto, p.Port, p.Addr, pid, p.Process)
}

// Matches reports whether the port matches the (case-insensitive) query.
// Empty query matches everything. Matches against port number or process name.
func (p Port) Matches(q string) bool {
	if q == "" {
		return true
	}
	q = strings.ToLower(q)
	if strings.Contains(strings.ToLower(p.Process), q) {
		return true
	}
	if strings.Contains(strconv.Itoa(p.Port), q) {
		return true
	}
	return false
}

// listCmd is overridden in tests.
var listCmd = defaultListCmd

func defaultListCmd() (string, []string) {
	if runtime.GOOS == "darwin" {
		return "lsof", []string{"-nP", "-iTCP", "-sTCP:LISTEN"}
	}
	return "ss", []string{"-tulpnH"}
}

// ListPorts runs the platform-specific command and parses the result.
func ListPorts() ([]Port, error) {
	name, args := listCmd()
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		// ss/lsof sometimes exit non-zero with partial output; still try to parse.
		if len(out) == 0 {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if runtime.GOOS == "darwin" {
		return parseLsof(string(out))
	}
	return parseSS(string(out))
}

// ssLine example:
// tcp   LISTEN 0  128  0.0.0.0:22  0.0.0.0:*  users:(("sshd",pid=123,fd=3))
var ssProcRe = regexp.MustCompile(`users:\(\("([^"]+)",pid=(\d+)`)

// parseSS parses the output of `ss -tulpnH`.
func parseSS(out string) ([]Port, error) {
	var ports []Port
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		proto := strings.ToLower(fields[0])
		if proto != "tcp" && proto != "udp" {
			continue
		}
		// For tcp, state is field 1; local addr is field 4. For udp, similar structure with ss -tulpn.
		local := ""
		switch {
		case len(fields) >= 5 && (fields[1] == "LISTEN" || fields[1] == "UNCONN"):
			local = fields[4]
		default:
			// fallback: find first field containing ':'
			for _, f := range fields[1:] {
				if strings.Contains(f, ":") {
					local = f
					break
				}
			}
		}
		addr, port, ok := splitHostPort(local)
		if !ok {
			continue
		}
		p := Port{Proto: proto, Port: port, Addr: addr, Process: "?"}
		if m := ssProcRe.FindStringSubmatch(line); m != nil {
			p.Process = m[1]
			if pid, err := strconv.Atoi(m[2]); err == nil {
				p.PID = pid
			}
		}
		ports = append(ports, p)
	}
	return ports, sc.Err()
}

// parseLsof parses `lsof -nP -iTCP -sTCP:LISTEN` output.
// Example line:
// nginx    1234 user  6u  IPv4 0x..  0t0  TCP *:8080 (LISTEN)
func parseLsof(out string) ([]Port, error) {
	var ports []Port
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			first = false
			if strings.HasPrefix(strings.TrimSpace(line), "COMMAND") {
				continue
			}
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		proto := strings.ToLower(fields[7]) // TCP / UDP
		if proto != "tcp" && proto != "udp" {
			continue
		}
		name := fields[8] // e.g. *:8080 or 127.0.0.1:3000
		addr, port, ok := splitHostPort(name)
		if !ok {
			continue
		}
		pid, _ := strconv.Atoi(fields[1])
		ports = append(ports, Port{
			Proto:   proto,
			Port:    port,
			Addr:    addr,
			PID:     pid,
			Process: fields[0],
		})
	}
	return ports, sc.Err()
}

// splitHostPort splits "host:port" / "[::]:port" / "*:port" into addr and int port.
func splitHostPort(s string) (string, int, bool) {
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return "", 0, false
	}
	host := s[:i]
	portStr := s[i+1:]
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, false
	}
	host = strings.TrimPrefix(strings.TrimSuffix(host, "]"), "[")
	if host == "" || host == "::" || host == "0.0.0.0" {
		// keep 0.0.0.0 as-is? spec: display as-is. but tests expect "*" for [::]
	}
	if host == "" || host == "::" {
		host = "*"
	}
	return host, port, true
}
