package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shirou/gopsutil/v4/disk"

	"personal-server/internal/httputil"
	"personal-server/internal/monitor"
)

var validDevicePathRe = regexp.MustCompile(`^/dev/[a-zA-Z0-9._-]+$`)

type PartitionInfo struct {
	Name       string `json:"name"`
	Device     string `json:"device"`
	SizeBytes  uint64 `json:"sizeBytes"`
	FSType     string `json:"fsType"`
	Mountpoint string `json:"mountpoint"`
	Label      string `json:"label"`
	UUID       string `json:"uuid"`
}

type PhysicalDrive struct {
	Name           string          `json:"name"`
	Device         string          `json:"device"`
	Model          string          `json:"model"`
	Vendor         string          `json:"vendor"`
	Serial         string          `json:"serial"`
	Firmware       string          `json:"firmware"`
	DriveType      string          `json:"driveType"` // "NVMe SSD" | "SSD" | "HDD" | "USB" | "Disk"
	Transport      string          `json:"transport"`
	SizeBytes      uint64          `json:"sizeBytes"`
	Removable      bool            `json:"removable"`
	Health         string          `json:"health"` // "healthy" | "warning" | "critical" | "unknown"
	TemperatureC   *int            `json:"temperatureC"`
	PowerOnHours   *int64          `json:"powerOnHours"`
	Partitions     []PartitionInfo `json:"partitions"`
	ReadBytesPerS  float64         `json:"readBytesPerSec"`
	WriteBytesPerS float64         `json:"writeBytesPerSec"`
}

type VolumeInfo struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	FSType      string  `json:"fsType"`
	ReadOnly    bool    `json:"readOnly"`
	TotalBytes  uint64  `json:"totalBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	FreeBytes   uint64  `json:"freeBytes"`
	UsedPercent float64 `json:"usedPercent"`
	Health      string  `json:"health"` // "healthy" | "warning" | "critical"
}

type StorageSummary struct {
	TotalCapacityBytes uint64  `json:"totalCapacityBytes"`
	UsedBytes          uint64  `json:"usedBytes"`
	FreeBytes          uint64  `json:"freeBytes"`
	UsedPercent        float64 `json:"usedPercent"`
	DriveCount         int     `json:"driveCount"`
	VolumeCount        int     `json:"volumeCount"`
	SmartctlAvailable  bool    `json:"smartctlAvailable"`
}

type StorageOverview struct {
	OS            string          `json:"os"`
	Hostname      string          `json:"hostname"`
	CollectedAt   int64           `json:"collectedAt"`
	Health        string          `json:"health"` // "healthy" | "warning" | "critical"
	HealthMessage string          `json:"healthMessage"`
	Summary       StorageSummary  `json:"summary"`
	Drives        []PhysicalDrive `json:"drives"`
	Volumes       []VolumeInfo    `json:"volumes"`
}

type SmartAttribute struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Value     int    `json:"value"`
	Worst     int    `json:"worst"`
	Threshold int    `json:"threshold"`
	RawString string `json:"rawString"`
	Status    string `json:"status"` // "ok" | "warning" | "failed"
}

type SmartDetail struct {
	Device         string           `json:"device"`
	Available      bool             `json:"available"`
	Message        string           `json:"message"`
	Model          string           `json:"model"`
	Serial         string           `json:"serial"`
	Firmware       string           `json:"firmware"`
	Protocol       string           `json:"protocol"`
	Passed         *bool            `json:"passed"`
	TemperatureC   *int             `json:"temperatureC"`
	PowerOnHours   *int64           `json:"powerOnHours"`
	PowerCycles    *int64           `json:"powerCycles"`
	PercentageUsed *int             `json:"percentageUsed"`
	Attributes     []SmartAttribute `json:"attributes"`
}

type ioSnapshot struct {
	at       time.Time
	counters map[string]disk.IOCountersStat
}

type Service struct {
	mu     sync.Mutex
	prevIO *ioSnapshot
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/overview", s.handleOverview)
	r.Get("/smart", s.handleSmart)
	return r
}

func (s *Service) handleOverview(w http.ResponseWriter, r *http.Request) {
	overview := s.CollectOverview(r.Context())
	httputil.WriteJSON(w, http.StatusOK, overview)
}

func (s *Service) handleSmart(w http.ResponseWriter, r *http.Request) {
	device := strings.TrimSpace(r.URL.Query().Get("device"))
	if !validDevicePathRe.MatchString(device) {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 장치 경로가 아닙니다.")
		return
	}
	detail := s.CollectSmart(r.Context(), device)
	httputil.WriteJSON(w, http.StatusOK, detail)
}

func (s *Service) CollectOverview(ctx context.Context) StorageOverview {
	hostname, _ := os.Hostname()
	volumes := collectVolumes()
	drives := collectPhysicalDrives(ctx, volumes)
	ioRates := s.sampleIORates()

	for i := range drives {
		if rate, ok := ioRates[drives[i].Name]; ok {
			drives[i].ReadBytesPerS = rate.readBps
			drives[i].WriteBytesPerS = rate.writeBps
		}
	}

	var totalBytes, usedBytes, freeBytes uint64
	overallHealth := "healthy"
	healthMsg := "모든 저장장치와 볼륨이 정상적으로 작동하고 있습니다."

	for _, v := range volumes {
		totalBytes += v.TotalBytes
		usedBytes += v.UsedBytes
		freeBytes += v.FreeBytes
		if v.Health == "critical" {
			overallHealth = "critical"
			healthMsg = fmt.Sprintf("볼륨 %s의 사용량이 90%%를 초과했습니다.", v.Name)
		} else if v.Health == "warning" && overallHealth == "healthy" {
			overallHealth = "warning"
			healthMsg = fmt.Sprintf("볼륨 %s의 사용량이 80%%를 초과했습니다.", v.Name)
		}
	}

	for _, d := range drives {
		if d.Health == "critical" {
			overallHealth = "critical"
			healthMsg = fmt.Sprintf("드라이브 %s에서 상태 이상이 감지되었습니다.", d.Device)
		} else if d.Health == "warning" && overallHealth == "healthy" {
			overallHealth = "warning"
			healthMsg = fmt.Sprintf("드라이브 %s의 상태를 점검하세요.", d.Device)
		}
	}

	var usedPct float64
	if totalBytes > 0 {
		usedPct = float64(int(float64(usedBytes)/float64(totalBytes)*1000+0.5)) / 10
	}

	_, smartErr := exec.LookPath("smartctl")

	return StorageOverview{
		OS:            runtime.GOOS,
		Hostname:      hostname,
		CollectedAt:   time.Now().Unix(),
		Health:        overallHealth,
		HealthMessage: healthMsg,
		Summary: StorageSummary{
			TotalCapacityBytes: totalBytes,
			UsedBytes:          usedBytes,
			FreeBytes:          freeBytes,
			UsedPercent:        usedPct,
			DriveCount:         len(drives),
			VolumeCount:        len(volumes),
			SmartctlAvailable:  smartErr == nil,
		},
		Drives:  drives,
		Volumes: volumes,
	}
}

type ioRate struct {
	readBps  float64
	writeBps float64
}

func (s *Service) sampleIORates() map[string]ioRate {
	rates := make(map[string]ioRate)
	// On Linux gopsutil reads /proc/diskstats safely; on macOS purego IOKit can segfault on nil CFString.
	if runtime.GOOS != "linux" {
		return rates
	}
	counters, err := disk.IOCounters()
	if err != nil || len(counters) == 0 {
		return rates
	}

	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.prevIO != nil {
		elapsed := now.Sub(s.prevIO.at).Seconds()
		if elapsed > 0.2 {
			for name, cur := range counters {
				prev, ok := s.prevIO.counters[name]
				if !ok {
					continue
				}
				var rBps, wBps float64
				if cur.ReadBytes >= prev.ReadBytes {
					rBps = float64(cur.ReadBytes-prev.ReadBytes) / elapsed
				}
				if cur.WriteBytes >= prev.WriteBytes {
					wBps = float64(cur.WriteBytes-prev.WriteBytes) / elapsed
				}
				rates[name] = ioRate{readBps: rBps, writeBps: wBps}
			}
		}
	}
	s.prevIO = &ioSnapshot{at: now, counters: counters}
	return rates
}

func collectVolumes() []VolumeInfo {
	baseDisks := monitor.CollectStorageDisks()
	parts, _ := disk.Partitions(false)

	partByDevice := make(map[string]disk.PartitionStat, len(parts))
	for _, p := range parts {
		if existing, ok := partByDevice[p.Device]; !ok || len(p.Mountpoint) < len(existing.Mountpoint) {
			partByDevice[p.Device] = p
		}
	}

	volumes := make([]VolumeInfo, 0, len(baseDisks))
	for _, d := range baseDisks {
		p := partByDevice[d.ID]
		mp := p.Mountpoint
		if mp == "" {
			if strings.Contains(d.Name, "(/)") {
				mp = "/"
			} else {
				mp = d.Name
			}
		}
		ro := false
		for _, opt := range p.Opts {
			if strings.EqualFold(opt, "ro") || strings.EqualFold(opt, "read-only") {
				ro = true
				break
			}
		}
		health := "healthy"
		if d.UsedPercent >= 90 {
			health = "critical"
		} else if d.UsedPercent >= 80 {
			health = "warning"
		}
		volumes = append(volumes, VolumeInfo{
			ID:          d.ID,
			Name:        d.Name,
			Device:      d.ID,
			Mountpoint:  mp,
			FSType:      p.Fstype,
			ReadOnly:    ro,
			TotalBytes:  d.TotalBytes,
			UsedBytes:   d.UsedBytes,
			FreeBytes:   d.FreeBytes,
			UsedPercent: d.UsedPercent,
			Health:      health,
		})
	}
	return volumes
}

func collectPhysicalDrives(ctx context.Context, volumes []VolumeInfo) []PhysicalDrive {
	if runtime.GOOS == "linux" {
		if drives, err := collectLinuxDrives(ctx); err == nil && len(drives) > 0 {
			return drives
		}
	}
	if runtime.GOOS == "darwin" {
		if drives, err := collectDarwinDrives(ctx, volumes); err == nil && len(drives) > 0 {
			return drives
		}
	}
	return fallbackDrivesFromVolumes(volumes)
}

type lsblkOutput struct {
	BlockDevices []lsblkDevice `json:"blockdevices"`
}

type lsblkDevice struct {
	Name       string          `json:"name"`
	KName      string          `json:"kname"`
	Path       string          `json:"path"`
	Type       string          `json:"type"`
	Size       json.RawMessage `json:"size"`
	Model      string          `json:"model"`
	Vendor     string          `json:"vendor"`
	Serial     string          `json:"serial"`
	Rev        string          `json:"rev"`
	Tran       string          `json:"tran"`
	Rota       json.RawMessage `json:"rota"`
	RM         json.RawMessage `json:"rm"`
	FSType     string          `json:"fstype"`
	Mountpoint string          `json:"mountpoint"`
	UUID       string          `json:"uuid"`
	Label      string          `json:"label"`
	Children   []lsblkDevice   `json:"children"`
}

func parseJSONUint64(raw json.RawMessage) uint64 {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if s == "" || s == "null" {
		return 0
	}
	v, _ := strconv.ParseUint(s, 10, 64)
	return v
}

func parseJSONBool(raw json.RawMessage) bool {
	s := strings.ToLower(strings.Trim(strings.TrimSpace(string(raw)), `"`))
	return s == "true" || s == "1"
}

func collectLinuxDrives(ctx context.Context) ([]PhysicalDrive, error) {
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		cctx,
		"lsblk",
		"-J",
		"-b",
		"-o",
		"NAME,KNAME,PATH,TYPE,SIZE,MODEL,VENDOR,SERIAL,REV,TRAN,ROTA,RM,FSTYPE,MOUNTPOINT,UUID,LABEL",
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseLsblkJSON(out)
}

func parseLsblkJSON(data []byte) ([]PhysicalDrive, error) {
	var parsed lsblkOutput
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	drives := make([]PhysicalDrive, 0)
	for _, dev := range parsed.BlockDevices {
		if dev.Type != "disk" {
			continue
		}
		name := strings.TrimSpace(dev.Name)
		if name == "" ||
			strings.HasPrefix(name, "loop") ||
			strings.HasPrefix(name, "ram") ||
			strings.HasPrefix(name, "zram") ||
			strings.HasPrefix(name, "sr") ||
			strings.HasPrefix(name, "fd") {
			continue
		}
		sizeBytes := parseJSONUint64(dev.Size)
		if sizeBytes == 0 {
			continue
		}

		devPath := strings.TrimSpace(dev.Path)
		if devPath == "" {
			devPath = "/dev/" + name
		}
		tran := strings.ToLower(strings.TrimSpace(dev.Tran))
		rota := parseJSONBool(dev.Rota)
		rm := parseJSONBool(dev.RM)

		driveType := classifyDriveType(tran, rota, rm)
		model := strings.TrimSpace(dev.Model)
		if model == "" {
			model = strings.TrimSpace(dev.Vendor)
		}
		if model == "" {
			model = name
		}

		parts := flattenLsblkPartitions(dev.Children)
		tempC := readLinuxDriveTemp(name)

		drives = append(drives, PhysicalDrive{
			Name:         name,
			Device:       devPath,
			Model:        model,
			Vendor:       strings.TrimSpace(dev.Vendor),
			Serial:       strings.TrimSpace(dev.Serial),
			Firmware:     strings.TrimSpace(dev.Rev),
			DriveType:    driveType,
			Transport:    strings.ToUpper(tran),
			SizeBytes:    sizeBytes,
			Removable:    rm,
			Health:       "healthy",
			TemperatureC: tempC,
			Partitions:   parts,
		})
	}

	sort.Slice(drives, func(i, j int) bool {
		return drives[i].Name < drives[j].Name
	})
	return drives, nil
}

func flattenLsblkPartitions(children []lsblkDevice) []PartitionInfo {
	out := make([]PartitionInfo, 0, len(children))
	for _, ch := range children {
		devPath := strings.TrimSpace(ch.Path)
		if devPath == "" && ch.Name != "" {
			devPath = "/dev/" + ch.Name
		}
		out = append(out, PartitionInfo{
			Name:       strings.TrimSpace(ch.Name),
			Device:     devPath,
			SizeBytes:  parseJSONUint64(ch.Size),
			FSType:     strings.TrimSpace(ch.FSType),
			Mountpoint: strings.TrimSpace(ch.Mountpoint),
			Label:      strings.TrimSpace(ch.Label),
			UUID:       strings.TrimSpace(ch.UUID),
		})
		if len(ch.Children) > 0 {
			out = append(out, flattenLsblkPartitions(ch.Children)...)
		}
	}
	return out
}

func classifyDriveType(tran string, rota bool, removable bool) string {
	switch {
	case tran == "nvme":
		return "NVMe SSD"
	case tran == "usb" || removable:
		return "USB"
	case !rota:
		return "SSD"
	case rota:
		return "HDD"
	default:
		return "Disk"
	}
}

func readLinuxDriveTemp(devName string) *int {
	patterns := []string{
		filepath.Join("/sys/block", devName, "device/hwmon/hwmon*/temp1_input"),
		filepath.Join("/sys/block", devName, "device/hwmon*/temp1_input"),
	}
	for _, pat := range patterns {
		matches, _ := filepath.Glob(pat)
		for _, path := range matches {
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			milli, err := strconv.Atoi(strings.TrimSpace(string(raw)))
			if err != nil || milli <= 0 {
				continue
			}
			c := milli / 1000
			if c > 0 && c < 120 {
				return &c
			}
		}
	}
	return nil
}

func collectDarwinDrives(ctx context.Context, volumes []VolumeInfo) ([]PhysicalDrive, error) {
	// Group volumes by base disk (e.g. /dev/disk3s1s1 -> disk3)
	byBase := make(map[string][]VolumeInfo)
	for _, v := range volumes {
		base := darwinBaseDisk(v.Device)
		if base == "" {
			base = filepath.Base(v.Device)
		}
		byBase[base] = append(byBase[base], v)
	}
	if len(byBase) == 0 {
		return nil, fmt.Errorf("no darwin volumes")
	}

	keys := make([]string, 0, len(byBase))
	for k := range byBase {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	drives := make([]PhysicalDrive, 0, len(keys))
	for _, base := range keys {
		vols := byBase[base]
		devPath := "/dev/" + base
		model := "Apple Storage"
		driveType := "SSD"
		transport := "APPLE"
		var sizeBytes uint64
		for _, v := range vols {
			if v.TotalBytes > sizeBytes {
				sizeBytes = v.TotalBytes
			}
		}

		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		out, err := exec.CommandContext(cctx, "diskutil", "info", devPath).Output()
		cancel()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				kv := strings.SplitN(line, ":", 2)
				if len(kv) != 2 {
					continue
				}
				k := strings.TrimSpace(kv[0])
				val := strings.TrimSpace(kv[1])
				switch k {
				case "Device / Media Name":
					if val != "" {
						model = val
					}
				case "Protocol":
					if val != "" {
						transport = val
					}
				case "Solid State":
					if strings.EqualFold(val, "Yes") {
						driveType = "SSD"
					} else if strings.EqualFold(val, "No") {
						driveType = "HDD"
					}
				}
			}
			if strings.Contains(strings.ToLower(transport), "nvme") || strings.Contains(strings.ToLower(transport), "apple fabric") {
				driveType = "NVMe SSD"
			}
		}

		parts := make([]PartitionInfo, 0, len(vols))
		for _, v := range vols {
			parts = append(parts, PartitionInfo{
				Name:       filepath.Base(v.Device),
				Device:     v.Device,
				SizeBytes:  v.TotalBytes,
				FSType:     v.FSType,
				Mountpoint: v.Mountpoint,
			})
		}

		drives = append(drives, PhysicalDrive{
			Name:       base,
			Device:     devPath,
			Model:      model,
			DriveType:  driveType,
			Transport:  transport,
			SizeBytes:  sizeBytes,
			Health:     "healthy",
			Partitions: parts,
		})
	}
	return drives, nil
}

func darwinBaseDisk(device string) string {
	base := filepath.Base(device)
	if !strings.HasPrefix(base, "disk") {
		return ""
	}
	rest := base[4:]
	idx := strings.IndexByte(rest, 's')
	if idx > 0 {
		return "disk" + rest[:idx]
	}
	return base
}

func fallbackDrivesFromVolumes(volumes []VolumeInfo) []PhysicalDrive {
	drives := make([]PhysicalDrive, 0, len(volumes))
	for _, v := range volumes {
		name := filepath.Base(v.Device)
		drives = append(drives, PhysicalDrive{
			Name:      name,
			Device:    v.Device,
			Model:     v.Name,
			DriveType: "Disk",
			SizeBytes: v.TotalBytes,
			Health:    v.Health,
			Partitions: []PartitionInfo{
				{
					Name:       name,
					Device:     v.Device,
					SizeBytes:  v.TotalBytes,
					FSType:     v.FSType,
					Mountpoint: v.Mountpoint,
				},
			},
		})
	}
	return drives
}
