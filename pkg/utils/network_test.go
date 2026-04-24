package utils

import (
	"reflect"
	"testing"
)

func TestParseIPRange(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		want      []string
		expectErr bool
	}{
		{
			name:      "Single IP",
			target:    "192.168.1.1",
			want:      []string{"192.168.1.1"},
			expectErr: false,
		},
		{
			name:      "CIDR /30",
			target:    "192.168.1.0/30",
			// Network is 192.168.1.0, Broadcast is 192.168.1.3
			// Usable IPs: 192.168.1.1, 192.168.1.2
			want:      []string{"192.168.1.1", "192.168.1.2"},
			expectErr: false,
		},
		{
			name:      "Invalid IP",
			target:    "999.999.999.999",
			want:      nil,
			expectErr: true,
		},
		{
			name:      "Invalid CIDR",
			target:    "192.168.1.1/33",
			want:      nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseIPRange(tt.target)
			if (err != nil) != tt.expectErr {
				t.Errorf("ParseIPRange() error = %v, expectErr %v", err, tt.expectErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseIPRange() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsePortRange(t *testing.T) {
	tests := []struct {
		name      string
		portStr   string
		want      []int
		expectErr bool
	}{
		{
			name:      "Single Port",
			portStr:   "80",
			want:      []int{80},
			expectErr: false,
		},
		{
			name:      "Port Range",
			portStr:   "80-82",
			want:      []int{80, 81, 82},
			expectErr: false,
		},
		{
			name:      "Multiple Ports",
			portStr:   "80,443",
			want:      []int{80, 443},
			expectErr: false,
		},
		{
			name:      "Mixed Ports",
			portStr:   "80,8080-8082",
			want:      []int{80, 8080, 8081, 8082},
			expectErr: false,
		},
		{
			name:      "Invalid Range",
			portStr:   "80-abc",
			want:      nil,
			expectErr: true,
		},
		{
			name:      "Invalid Format",
			portStr:   "80-90-100",
			want:      nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePortRange(tt.portStr)
			if (err != nil) != tt.expectErr {
				t.Errorf("ParsePortRange() error = %v, expectErr %v", err, tt.expectErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParsePortRange() = %v, want %v", got, tt.want)
			}
		})
	}
}
