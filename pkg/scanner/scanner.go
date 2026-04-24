package scanner

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"mdns-scanner/pkg/models"

	"github.com/miekg/dns"
)

// Scanner handles the concurrent mDNS scanning
type Scanner struct {
	IPs      []string
	Ports    []int
	Threads  int
	Timeout  time.Duration
	Results  map[string]*models.Asset
	resultMu sync.Mutex
}

func NewScanner(ips []string, ports []int, threads int, timeout time.Duration) *Scanner {
	return &Scanner{
		IPs:     ips,
		Ports:   ports,
		Threads: threads,
		Timeout: timeout,
		Results: make(map[string]*models.Asset),
	}
}

// Run starts the scanning process
func (s *Scanner) Run(ctx context.Context) {
	type Task struct {
		IP   string
		Port int
	}

	taskChan := make(chan Task, len(s.IPs)*len(s.Ports))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < s.Threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case task, ok := <-taskChan:
					if !ok {
						return
					}
					s.probe(task.IP, task.Port)
				}
			}
		}()
	}

	// Feed tasks
	for _, ip := range s.IPs {
		for _, port := range s.Ports {
			taskChan <- Task{IP: ip, Port: port}
		}
	}
	close(taskChan)

	// Wait for all workers to finish
	wg.Wait()
}

func (s *Scanner) probe(ip string, port int) {
	client := new(dns.Client)
	client.Net = "udp"
	client.Timeout = s.Timeout

	m := new(dns.Msg)
	// Query _services._dns-sd._udp.local. to get all services
	m.SetQuestion("_services._dns-sd._udp.local.", dns.TypePTR)
	m.RecursionDesired = false

	target := fmt.Sprintf("%s:%d", ip, port)
	r, _, err := client.Exchange(m, target)
	if err != nil {
		return
	}

	if r != nil && len(r.Answer) > 0 {
		asset := s.parseResponse(r, ip, port)
		if len(asset.Services) > 0 {
			s.resultMu.Lock()
			if existing, ok := s.Results[ip]; ok {
				// Merge services
				for k, v := range asset.Services {
					existing.Services[k] = v
				}
			} else {
				s.Results[ip] = asset
			}
			s.resultMu.Unlock()
		}
	}
}

func (s *Scanner) parseResponse(r *dns.Msg, targetIP string, targetPort int) *models.Asset {
	asset := models.NewAsset(targetIP)

	// Map instance names to services
	instances := make(map[string]*models.Service)

	getService := func(instance string) *models.Service {
		if _, ok := instances[instance]; !ok {
			instances[instance] = &models.Service{
				Banner:   make(map[string]string),
				Protocol: "tcp", // Default, we will parse from name if possible
			}
		}
		return instances[instance]
	}

	allRecords := append(r.Answer, r.Extra...)
	allRecords = append(allRecords, r.Ns...)

	// Pass 1: Handle PTR to discover instances and base types
	for _, rr := range allRecords {
		if ptr, ok := rr.(*dns.PTR); ok {
			// e.g. _http._tcp.local. -> slw-nas._http._tcp.local.
			svcType, protocol := parseServiceType(ptr.Hdr.Name)
			if svcType != "" {
				svc := getService(ptr.Ptr)
				svc.Type = svcType
				svc.Protocol = protocol
				svc.Answers = append(svc.Answers, strings.TrimSuffix(ptr.Hdr.Name, "."))
			}
		}
	}

	// Pass 2: SRV, TXT, A, AAAA
	for _, rr := range allRecords {
		switch v := rr.(type) {
		case *dns.SRV:
			svc := getService(v.Hdr.Name)
			svc.Port = int(v.Port)
			svc.Hostname = strings.TrimSuffix(v.Target, ".")
			svc.TTL = v.Hdr.Ttl
			// extract name from instance like "slw-nas._http._tcp.local."
			svc.Name = extractNameFromInstance(v.Hdr.Name)

		case *dns.TXT:
			svc := getService(v.Hdr.Name)
			for _, txt := range v.Txt {
				parts := strings.SplitN(txt, "=", 2)
				if len(parts) == 2 {
					svc.Banner[parts[0]] = parts[1]
				} else if len(parts) == 1 {
					svc.Banner[parts[0]] = ""
				}
			}
			svc.TTL = v.Hdr.Ttl

		case *dns.A:
			// A records usually point to the Hostname
			for _, svc := range instances {
				if svc.Hostname == strings.TrimSuffix(v.Hdr.Name, ".") {
					svc.IPv4 = v.A.String()
				}
			}

		case *dns.AAAA:
			for _, svc := range instances {
				if svc.Hostname == strings.TrimSuffix(v.Hdr.Name, ".") {
					svc.IPv6 = v.AAAA.String()
				}
			}
		}
	}

	// Move instances to Asset.Services using formatted key
	for _, svc := range instances {
		if svc.Type != "" {
			// Fallback to target port if SRV didn't provide one
			if svc.Port == 0 {
				svc.Port = targetPort
			}
			if svc.IPv4 == "" {
				svc.IPv4 = targetIP
			}
			key := fmt.Sprintf("%d/%s %s", svc.Port, svc.Protocol, svc.Type)
			asset.Services[key] = svc
		}
	}

	return asset
}

func parseServiceType(ptrName string) (string, string) {
	// _http._tcp.local. -> http, tcp
	parts := strings.Split(ptrName, ".")
	if len(parts) >= 2 {
		svcType := strings.TrimPrefix(parts[0], "_")
		protocol := strings.TrimPrefix(parts[1], "_")
		return svcType, protocol
	}
	return "", "udp"
}

func extractNameFromInstance(instance string) string {
	// slw-nas._http._tcp.local. -> slw-nas
	parts := strings.SplitN(instance, ".", 2)
	if len(parts) > 0 {
		// Clean up escape characters if any
		return strings.ReplaceAll(parts[0], "\\", "")
	}
	return instance
}
