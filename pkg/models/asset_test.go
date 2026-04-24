package models

import (
	"strings"
	"testing"
)

func TestPrintFormat(t *testing.T) {
	asset := NewAsset("192.168.1.10")

	// Mock workstation service
	asset.Services["9/tcp workstation"] = &Service{
		Port:     9,
		Protocol: "tcp",
		Type:     "workstation",
		Name:     "slw-nas [24:5e:be:69:a3:13]",
		IPv4:     "192.168.1.10",
		IPv6:     "fe80::265e:beff:fe69:a313",
		Hostname: "slw-nas.local",
		TTL:      10,
		Answers:  []string{"_workstation._tcp.local"},
	}

	// Mock qdiscover service
	asset.Services["5000/tcp qdiscover"] = &Service{
		Port:     5000,
		Protocol: "tcp",
		Type:     "qdiscover",
		Name:     "slw-nas",
		IPv4:     "192.168.1.10",
		Hostname: "slw-nas.local",
		TTL:      10,
		Banner: map[string]string{
			"model":        "TS-X64",
			"displayModel": "TS-464C",
			"fwVer":        "5.2.9",
		},
		Answers: []string{"_qdiscover._tcp.local"},
	}

	out := asset.PrintFormat()

	// Check essential parts
	if !strings.Contains(out, "services:") {
		t.Errorf("PrintFormat() missing 'services:'")
	}
	if !strings.Contains(out, "5000/tcp qdiscover:") {
		t.Errorf("PrintFormat() missing '5000/tcp qdiscover:'")
	}
	if !strings.Contains(out, "displayModel=TS-464C,fwVer=5.2.9,model=TS-X64") {
		t.Errorf("PrintFormat() missing expected sorted banner string, got: \n%s", out)
	}
	if !strings.Contains(out, "answers:\nPTR:\n") {
		t.Errorf("PrintFormat() missing answers block")
	}
	if !strings.Contains(out, "_qdiscover._tcp.local") {
		t.Errorf("PrintFormat() missing PTR answer _qdiscover._tcp.local")
	}
}
