package models

import (
	"fmt"
	"sort"
	"strings"
)

// Asset represents all discovered services on a single IP
type Asset struct {
	IP       string
	Services map[string]*Service // Key is port/protocol serviceName, e.g., "5000/tcp http"
}

// Service represents a single discovered service via mDNS
type Service struct {
	Port     int
	Protocol string // tcp, udp
	Type     string // http, smb, workstation, qdiscover, etc.
	Name     string // slw-nas
	IPv4     string
	IPv6     string
	Hostname string
	TTL      uint32
	Banner   map[string]string // Parsed from TXT records
	Answers  []string          // Original PTR records for answers section
}

// NewAsset creates a new Asset
func NewAsset(ip string) *Asset {
	return &Asset{
		IP:       ip,
		Services: make(map[string]*Service),
	}
}

// PrintFormat formats the asset exactly like the query.md example
func (a *Asset) PrintFormat() string {
	var sb strings.Builder

	sb.WriteString("services:\n")

	// Sort services to ensure deterministic output
	var svcKeys []string
	for k := range a.Services {
		svcKeys = append(svcKeys, k)
	}
	sort.Strings(svcKeys)

	allAnswers := make(map[string]struct{})

	for _, k := range svcKeys {
		svc := a.Services[k]
		if svc.Port == 0 || svc.Type == "device-info" {
			sb.WriteString(fmt.Sprintf("%s:\n", svc.Type))
		} else {
			sb.WriteString(fmt.Sprintf("%d/%s %s:\n", svc.Port, svc.Protocol, svc.Type))
		}
		if svc.Name != "" {
			sb.WriteString(fmt.Sprintf("Name=%s\n", svc.Name))
		}
		if svc.IPv4 != "" {
			sb.WriteString(fmt.Sprintf("IPv4=%s\n", svc.IPv4))
		}
		if svc.IPv6 != "" {
			sb.WriteString(fmt.Sprintf("IPv6=%s\n", svc.IPv6))
		}
		if svc.Hostname != "" {
			sb.WriteString(fmt.Sprintf("Hostname=%s\n", svc.Hostname))
		}
		if svc.TTL > 0 {
			sb.WriteString(fmt.Sprintf("TTL=%d\n", svc.TTL))
		}

		// Print specific banner items based on service type to match the example closely
		// or print all TXT records joined by comma.
		if len(svc.Banner) > 0 {
			if svc.Type == "http" && svc.Banner["path"] != "" {
				sb.WriteString(fmt.Sprintf("path=%s\n", svc.Banner["path"]))
			} else if svc.Type == "device-info" && svc.Banner["model"] != "" {
				sb.WriteString(fmt.Sprintf("model=%s\n", svc.Banner["model"]))
			} else {
				// General TXT printing for other types like qdiscover
				var bannerItems []string
				for bk, bv := range svc.Banner {
					if bv == "" {
						bannerItems = append(bannerItems, bk)
					} else {
						bannerItems = append(bannerItems, fmt.Sprintf("%s=%s", bk, bv))
					}
				}
				sort.Strings(bannerItems)
				sb.WriteString(strings.Join(bannerItems, ",") + "\n")
			}
		}

		// Collect answers
		for _, ans := range svc.Answers {
			allAnswers[ans] = struct{}{}
		}
	}

	if len(allAnswers) > 0 {
		sb.WriteString("answers:\n")
		sb.WriteString("PTR:\n")
		var ansList []string
		for ans := range allAnswers {
			ansList = append(ansList, ans)
		}
		sort.Strings(ansList)
		for _, ans := range ansList {
			sb.WriteString(ans + "\n")
		}
	}

	return sb.String()
}
