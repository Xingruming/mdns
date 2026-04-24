package scanner

import (
	"testing"
)

func TestParseServiceType(t *testing.T) {
	tests := []struct {
		name         string
		ptrName      string
		wantSvcType  string
		wantProtocol string
	}{
		{
			name:         "HTTP over TCP",
			ptrName:      "_http._tcp.local.",
			wantSvcType:  "http",
			wantProtocol: "tcp",
		},
		{
			name:         "SMB over TCP",
			ptrName:      "_smb._tcp.local.",
			wantSvcType:  "smb",
			wantProtocol: "tcp",
		},
		{
			name:         "Custom service over UDP",
			ptrName:      "_custom._udp.local.",
			wantSvcType:  "custom",
			wantProtocol: "udp",
		},
		{
			name:         "Invalid format",
			ptrName:      "invalid_name",
			wantSvcType:  "",
			wantProtocol: "udp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSvcType, gotProtocol := parseServiceType(tt.ptrName)
			if gotSvcType != tt.wantSvcType {
				t.Errorf("parseServiceType() gotSvcType = %v, want %v", gotSvcType, tt.wantSvcType)
			}
			if gotProtocol != tt.wantProtocol {
				t.Errorf("parseServiceType() gotProtocol = %v, want %v", gotProtocol, tt.wantProtocol)
			}
		})
	}
}

func TestExtractNameFromInstance(t *testing.T) {
	tests := []struct {
		name     string
		instance string
		want     string
	}{
		{
			name:     "Standard Name",
			instance: "slw-nas._http._tcp.local.",
			want:     "slw-nas",
		},
		{
			name:     "Name with escaped chars",
			instance: "slw-nas\\(AFP\\)._afpovertcp._tcp.local.",
			want:     "slw-nas(AFP)",
		},
		{
			name:     "Name with space",
			instance: "MacBook\\ Pro._device-info._tcp.local.",
			want:     "MacBook Pro",
		},
		{
			name:     "No dots",
			instance: "justaname",
			want:     "justaname",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractNameFromInstance(tt.instance); got != tt.want {
				t.Errorf("extractNameFromInstance() = %v, want %v", got, tt.want)
			}
		})
	}
}
