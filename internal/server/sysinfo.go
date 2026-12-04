package server

import (
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"

	"personal-server/internal/httputil"
)

type NetworkIfaceInfo struct {
	Name        string   `json:"name"`
	MAC         string   `json:"mac"`
	IPv4        []string `json:"ipv4"`
	IsTailscale bool     `json:"isTailscale"`
	Up          bool     `json:"up"`
}

func handleSystemInfo(deps Dependencies, accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		hostname, _ := os.Hostname()
		platform := runtime.GOOS
		platformVersion := ""
		kernelVersion := ""
		var uptimeSec uint64

		if hInfo, err := host.Info(); err == nil {
			if hInfo.Hostname != "" {
				hostname = hInfo.Hostname
			}
			if hInfo.Platform != "" {
				platform = hInfo.Platform
			}
			platformVersion = hInfo.PlatformVersion
			kernelVersion = hInfo.KernelVersion
			uptimeSec = hInfo.Uptime
		}

		cpuModel := ""
		if infos, err := cpu.Info(); err == nil && len(infos) > 0 {
			cpuModel = strings.TrimSpace(infos[0].ModelName)
		}

		var memTotal, memUsed uint64
		if vm, err := mem.VirtualMemory(); err == nil {
			memTotal = vm.Total
			memUsed = vm.Used
		}

		ifaces := make([]NetworkIfaceInfo, 0)
		tailscaleIP := ""
		if sysIfaces, err := net.Interfaces(); err == nil {
			for _, iface := range sysIfaces {
				if iface.Flags&net.FlagLoopback != 0 {
					continue
				}
				addrs, err := iface.Addrs()
				if err != nil {
					continue
				}
				var v4s []string
				for _, addr := range addrs {
					var ip net.IP
					switch v := addr.(type) {
					case *net.IPNet:
						ip = v.IP
					case *net.IPAddr:
						ip = v.IP
					}
					if ip == nil || ip.IsLoopback() {
						continue
					}
					if ipv4 := ip.To4(); ipv4 != nil {
						ipStr := ipv4.String()
						v4s = append(v4s, ipStr)
						if strings.HasPrefix(iface.Name, "tailscale") || strings.HasPrefix(ipStr, "100.") {
							if tailscaleIP == "" {
								tailscaleIP = ipStr
							}
						}
					}
				}
				if len(v4s) == 0 {
					continue
				}
				isTS := strings.HasPrefix(iface.Name, "tailscale") || strings.HasPrefix(iface.Name, "utun") && tailscaleIP != "" && v4s[0] == tailscaleIP
				ifaces = append(ifaces, NetworkIfaceInfo{
					Name:        iface.Name,
					MAC:         iface.HardwareAddr.String(),
					IPv4:        v4s,
					IsTailscale: isTS,
					Up:          iface.Flags&net.FlagUp != 0,
				})
			}
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"hostname":        hostname,
			"os":              runtime.GOOS,
			"arch":            runtime.GOARCH,
			"platform":        platform,
			"platformVersion": platformVersion,
			"kernelVersion":   kernelVersion,
			"goVersion":       runtime.Version(),
			"cpuModel":        cpuModel,
			"cpuCores":        runtime.NumCPU(),
			"memTotalBytes":   memTotal,
			"memUsedBytes":    memUsed,
			"uptimeSeconds":   uptimeSec,
			"appUptimeSec":    int64(time.Since(deps.Started).Seconds()),
			"accessTier":      accessTier,
			"tailscaleIp":     tailscaleIP,
			"publicAddr":      deps.Config.Server.PublicAddr,
			"privateAddr":     deps.Config.Server.PrivateAddr,
			"interfaces":      ifaces,
		})
	}
}
