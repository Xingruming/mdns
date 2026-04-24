package utils

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// ParseIPRange parses CIDR, single IP, or hyphenated IP range into a slice of IPs
func ParseIPRange(target string) ([]string, error) {
	var ips []string

	// Check if CIDR
	if strings.Contains(target, "/") {
		ipAddr, ipNet, err := net.ParseCIDR(target)
		if err != nil {
			return nil, err
		}
		for ip := ipAddr.Mask(ipNet.Mask); ipNet.Contains(ip); inc(ip) {
			ips = append(ips, ip.String())
		}
		// Remove network address and broadcast address for IPv4
		if len(ips) > 2 && ips[0] == ipAddr.Mask(ipNet.Mask).String() {
			ips = ips[1 : len(ips)-1]
		}
		return ips, nil
	}

	// If single IP
	parsedIP := net.ParseIP(target)
	if parsedIP != nil {
		return []string{parsedIP.String()}, nil
	}

	return nil, fmt.Errorf("invalid IP format: %s", target)
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// ParsePortRange parses "80", "1-65535", "80,443" into a slice of integers
func ParsePortRange(portStr string) ([]int, error) {
	var ports []int

	parts := strings.Split(portStr, ",")
	for _, p := range parts {
		if strings.Contains(p, "-") {
			rangeParts := strings.Split(p, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("invalid port range: %s", p)
			}
			start, err := strconv.Atoi(rangeParts[0])
			if err != nil {
				return nil, err
			}
			end, err := strconv.Atoi(rangeParts[1])
			if err != nil {
				return nil, err
			}
			for i := start; i <= end; i++ {
				ports = append(ports, i)
			}
		} else {
			port, err := strconv.Atoi(p)
			if err != nil {
				return nil, err
			}
			ports = append(ports, port)
		}
	}
	return ports, nil
}
