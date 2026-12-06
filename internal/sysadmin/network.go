package sysadmin

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	psnet "github.com/shirou/gopsutil/v4/net"

	"personal-server/internal/httputil"
)

type NetworkInterfaceInfo struct {
	Name       string   `json:"name"`
	MAC        string   `json:"mac"`
	MTU        int      `json:"mtu"`
	Up         bool     `json:"up"`
	Running    bool     `json:"running"`
	Loopback   bool     `json:"loopback"`
	IPv4       []string `json:"ipv4"`
	IPv6       []string `json:"ipv6"`
	BytesSent  uint64   `json:"bytesSent"`
	BytesRecv  uint64   `json:"bytesRecv"`
	Kind       string   `json:"kind"` // "ethernet" | "wifi" | "vpn" | "bridge" | "loopback" | "other"
}

type VPNStatus struct {
	Name      string   `json:"name"`
	Installed bool     `json:"installed"`
	Connected bool     `json:"connected"`
	State     string   `json:"state"`
	IPs       []string `json:"ips"`
	Hostname  string   `json:"hostname"`
	Peers     int      `json:"peers"`
	Detail    string   `json:"detail"`
}

func classifyInterface(name string, isLoopback bool) string {
	if isLoopback {
		return "loopback"
	}
	lower := strings.ToLower(name)
	switch {
	case strings.HasPrefix(lower, "tailscale"), strings.HasPrefix(lower, "utun"), strings.HasPrefix(lower, "wg"), strings.HasPrefix(lower, "tun"):
		return "vpn"
	case strings.HasPrefix(lower, "docker"), strings.HasPrefix(lower, "br-"), strings.HasPrefix(lower, "veth"), strings.HasPrefix(lower, "virbr"):
		return "bridge"
	case strings.HasPrefix(lower, "wl"), strings.HasPrefix(lower, "wifi"):
		return "wifi"
	case strings.HasPrefix(lower, "en"), strings.HasPrefix(lower, "eth"), strings.HasPrefix(lower, "eno"), strings.HasPrefix(lower, "enp"):
		return "ethernet"
	default:
		return "other"
	}
}

func collectNetworkInterfaces() []NetworkInterfaceInfo {
	ifaces, err := net.Interfaces()
	if err != nil {
		return []NetworkInterfaceInfo{}
	}

	ioMap := make(map[string]psnet.IOCountersStat)
	if counters, ioErr := psnet.IOCounters(true); ioErr == nil {
		for _, c := range counters {
			ioMap[c.Name] = c
		}
	}

	out := make([]NetworkInterfaceInfo, 0, len(ifaces))
	for _, iface := range ifaces {
		isLoopback := iface.Flags&net.FlagLoopback != 0
		isUp := iface.Flags&net.FlagUp != 0
		isRunning := iface.Flags&net.FlagRunning != 0

		info := NetworkInterfaceInfo{
			Name:     iface.Name,
			MAC:      iface.HardwareAddr.String(),
			MTU:      iface.MTU,
			Up:       isUp,
			Running:  isRunning,
			Loopback: isLoopback,
			IPv4:     []string{},
			IPv6:     []string{},
			Kind:     classifyInterface(iface.Name, isLoopback),
		}
		if c, ok := ioMap[iface.Name]; ok {
			info.BytesSent = c.BytesSent
			info.BytesRecv = c.BytesRecv
		}

		if addrs, addrErr := iface.Addrs(); addrErr == nil {
			for _, a := range addrs {
				ipNet, ok := a.(*net.IPNet)
				if !ok || ipNet.IP == nil {
					continue
				}
				if v4 := ipNet.IP.To4(); v4 != nil {
					info.IPv4 = append(info.IPv4, ipNet.String())
				} else if !ipNet.IP.IsLinkLocalUnicast() {
					info.IPv6 = append(info.IPv6, ipNet.String())
				}
			}
		}

		// Hide inactive virtual veth interfaces with no IP addresses to keep UI clean.
		if strings.HasPrefix(strings.ToLower(iface.Name), "veth") && len(info.IPv4) == 0 && len(info.IPv6) == 0 {
			continue
		}
		out = append(out, info)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Loopback != out[j].Loopback {
			return !out[i].Loopback
		}
		if (len(out[i].IPv4) > 0) != (len(out[j].IPv4) > 0) {
			return len(out[i].IPv4) > 0
		}
		if out[i].Up != out[j].Up {
			return out[i].Up
		}
		return out[i].Name < out[j].Name
	})

	return out
}

func detectTailscale() VPNStatus {
	st := VPNStatus{
		Name:  "Tailscale",
		State: "미설치",
		IPs:   []string{},
	}
	raw, err := runCommandWithTimeout(3*time.Second, "tailscale", "status", "--json")
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "executable file not found") {
			return st
		}
		st.Installed = true
		st.State = "연결 안 됨"
		st.Detail = strings.TrimSpace(string(raw))
		return st
	}
	st.Installed = true

	var payload struct {
		BackendState string   `json:"BackendState"`
		TailscaleIPs []string `json:"TailscaleIPs"`
		Self         struct {
			HostName string `json:"HostName"`
			DNSName  string `json:"DNSName"`
		} `json:"Self"`
		Peer map[string]struct {
			Online bool `json:"Online"`
		} `json:"Peer"`
	}
	if unmarshalErr := json.Unmarshal(raw, &payload); unmarshalErr != nil {
		st.State = "상태 파싱 오류"
		return st
	}
	st.State = payload.BackendState
	st.Connected = strings.EqualFold(payload.BackendState, "Running")
	if len(payload.TailscaleIPs) > 0 {
		st.IPs = payload.TailscaleIPs
	}
	st.Hostname = strings.TrimSuffix(payload.Self.DNSName, ".")
	if st.Hostname == "" {
		st.Hostname = payload.Self.HostName
	}
	onlinePeers := 0
	for _, p := range payload.Peer {
		if p.Online {
			onlinePeers++
		}
	}
	st.Peers = onlinePeers
	return st
}

func detectWireGuard(ifaces []NetworkInterfaceInfo) VPNStatus {
	st := VPNStatus{
		Name:  "WireGuard",
		State: "미사용",
		IPs:   []string{},
	}
	for _, iface := range ifaces {
		if strings.HasPrefix(strings.ToLower(iface.Name), "wg") {
			st.Installed = true
			if iface.Up {
				st.Connected = true
				st.State = "연결됨 (" + iface.Name + ")"
			} else {
				st.State = "중지됨 (" + iface.Name + ")"
			}
			st.IPs = append(st.IPs, iface.IPv4...)
		}
	}
	if !st.Installed {
		if raw, err := runCommandWithTimeout(2*time.Second, "wg", "show", "interfaces"); err == nil {
			st.Installed = true
			names := strings.Fields(strings.TrimSpace(string(raw)))
			if len(names) > 0 {
				st.Connected = true
				st.State = "활성 (" + strings.Join(names, ", ") + ")"
			}
		}
	}
	return st
}

func (s *Service) handleNetworkStatus(w http.ResponseWriter, _ *http.Request) {
	hostname, _ := os.Hostname()
	ifaces := collectNetworkInterfaces()
	vpns := []VPNStatus{
		detectTailscale(),
		detectWireGuard(ifaces),
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"hostname":   hostname,
		"interfaces": ifaces,
		"vpns":       vpns,
	})
}
