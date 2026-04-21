package modules

import (
	"net"
	"os/exec"
	"regexp"

	psnet "github.com/shirou/gopsutil/v3/net"
)

type NetworkStats struct {
	Interface string
	IP        string
	Ping      string
	Download  uint64 // bytes/sec
	Upload    uint64 // bytes/sec
}

func GetNetworkStats() NetworkStats {
	stats := NetworkStats{Ping: "timeout"}

	// Active Interface & IP
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp != 0 && iface.Flags&net.FlagLoopback == 0 {
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						stats.Interface = iface.Name
						stats.IP = ipnet.IP.String()
						break
					}
				}
			}
		}
		if stats.IP != "" {
			break
		}
	}

	// Ping
	cmd := exec.Command("ping", "-c", "1", "-W", "1", "8.8.8.8")
	out, err := cmd.Output()
	if err == nil {
		re := regexp.MustCompile(`time=([\d\.]+) ms`)
		match := re.FindStringSubmatch(string(out))
		if len(match) > 1 {
			stats.Ping = match[1] + "ms"
		}
	}

	return stats
}

func GetNetIOCounters() (uint64, uint64, error) {
	counters, err := psnet.IOCounters(false)
	if err != nil || len(counters) == 0 {
		return 0, 0, err
	}
	return counters[0].BytesRecv, counters[0].BytesSent, nil
}
