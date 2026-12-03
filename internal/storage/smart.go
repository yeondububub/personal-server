package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type smartctlJSON struct {
	ModelName       string `json:"model_name"`
	SerialNumber    string `json:"serial_number"`
	FirmwareVersion string `json:"firmware_version"`
	Device          struct {
		Protocol string `json:"protocol"`
	} `json:"device"`
	SmartStatus *struct {
		Passed bool `json:"passed"`
	} `json:"smart_status"`
	Temperature *struct {
		Current int `json:"current"`
	} `json:"temperature"`
	PowerOnTime *struct {
		Hours int64 `json:"hours"`
	} `json:"power_on_time"`
	PowerCycleCount *int64 `json:"power_cycle_count"`
	AtaSmartAttrs   *struct {
		Table []struct {
			ID         int    `json:"id"`
			Name       string `json:"name"`
			Value      int    `json:"value"`
			Worst      int    `json:"worst"`
			Thresh     int    `json:"thresh"`
			WhenFailed string `json:"when_failed"`
			Raw        struct {
				Value  int64  `json:"value"`
				String string `json:"string"`
			} `json:"raw"`
		} `json:"table"`
	} `json:"ata_smart_attributes"`
	NvmeSmartLog *struct {
		CriticalWarning         int   `json:"critical_warning"`
		Temperature             int   `json:"temperature"`
		AvailableSpare          int   `json:"available_spare"`
		AvailableSpareThreshold int   `json:"available_spare_threshold"`
		PercentageUsed          int   `json:"percentage_used"`
		DataUnitsRead           int64 `json:"data_units_read"`
		DataUnitsWritten        int64 `json:"data_units_written"`
		PowerCycles             int64 `json:"power_cycles"`
		PowerOnHours            int64 `json:"power_on_hours"`
		UnsafeShutdowns         int64 `json:"unsafe_shutdowns"`
		MediaErrors             int64 `json:"media_errors"`
	} `json:"nvme_smart_health_information_log"`
	Smartctl struct {
		ExitStatus int `json:"exit_status"`
		Messages   []struct {
			String   string `json:"string"`
			Severity string `json:"severity"`
		} `json:"messages"`
	} `json:"smartctl"`
}

func (s *Service) CollectSmart(ctx context.Context, device string) SmartDetail {
	detail := SmartDetail{
		Device:     device,
		Attributes: make([]SmartAttribute, 0),
	}

	smartctlPath, err := exec.LookPath("smartctl")
	if err != nil {
		detail.Available = false
		if runtime.GOOS == "linux" {
			detail.Message = "서버에 smartmontools가 설치되어 있지 않습니다. (sudo apt install smartmontools)"
		} else {
			detail.Message = "현재 환경에 smartctl이 설치되어 있지 않습니다."
		}
		return detail
	}

	raw, runErr := runSmartctl(ctx, smartctlPath, device, false)
	if len(raw) == 0 && runtime.GOOS == "linux" {
		raw, runErr = runSmartctl(ctx, smartctlPath, device, true)
	}
	if len(raw) == 0 {
		detail.Available = false
		if runErr != nil {
			detail.Message = fmt.Sprintf("S.M.A.R.T. 정보를 읽지 못했습니다: %v", runErr)
		} else {
			detail.Message = "S.M.A.R.T. 정보를 읽지 못했습니다."
		}
		return detail
	}

	parsed, err := parseSmartctlJSON(device, raw)
	if err != nil {
		detail.Available = false
		detail.Message = "S.M.A.R.T. 출력 파싱에 실패했습니다."
		return detail
	}

	// If permission denied on Linux and we haven't tried sudo -n yet, retry once with sudo -n.
	if !parsed.Available && runtime.GOOS == "linux" && strings.Contains(strings.ToLower(parsed.Message), "permission") {
		if sudoRaw, _ := runSmartctl(ctx, smartctlPath, device, true); len(sudoRaw) > 0 {
			if sudoParsed, pErr := parseSmartctlJSON(device, sudoRaw); pErr == nil {
				return sudoParsed
			}
		}
	}

	return parsed
}

func runSmartctl(ctx context.Context, smartctlPath, device string, useSudo bool) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if useSudo {
		cmd = exec.CommandContext(cctx, "sudo", "-n", smartctlPath, "-j", "-a", device)
	} else {
		cmd = exec.CommandContext(cctx, smartctlPath, "-j", "-a", device)
	}
	// smartctl returns non-zero exit codes even on valid JSON (bitmask for warnings/attributes).
	out, err := cmd.Output()
	return out, err
}

func parseSmartctlJSON(device string, data []byte) (SmartDetail, error) {
	var raw smartctlJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return SmartDetail{}, err
	}

	detail := SmartDetail{
		Device:     device,
		Model:      strings.TrimSpace(raw.ModelName),
		Serial:     strings.TrimSpace(raw.SerialNumber),
		Firmware:   strings.TrimSpace(raw.FirmwareVersion),
		Protocol:   strings.TrimSpace(raw.Device.Protocol),
		Attributes: make([]SmartAttribute, 0),
	}

	// Detect fatal open/permission errors from smartctl messages.
	var errMsgs []string
	for _, m := range raw.Smartctl.Messages {
		if strings.EqualFold(m.Severity, "error") && strings.TrimSpace(m.String) != "" {
			errMsgs = append(errMsgs, strings.TrimSpace(m.String))
		}
	}

	if raw.SmartStatus != nil {
		passed := raw.SmartStatus.Passed
		detail.Passed = &passed
	}
	if raw.Temperature != nil && raw.Temperature.Current > 0 {
		t := raw.Temperature.Current
		detail.TemperatureC = &t
	}
	if raw.PowerOnTime != nil {
		h := raw.PowerOnTime.Hours
		detail.PowerOnHours = &h
	}
	if raw.PowerCycleCount != nil {
		c := *raw.PowerCycleCount
		detail.PowerCycles = &c
	}

	if raw.AtaSmartAttrs != nil {
		for _, attr := range raw.AtaSmartAttrs.Table {
			status := "ok"
			if attr.WhenFailed != "" && attr.WhenFailed != "-" {
				status = "failed"
			} else if attr.Thresh > 0 && attr.Value <= attr.Thresh+5 {
				status = "warning"
			}
			rawStr := strings.TrimSpace(attr.Raw.String)
			if rawStr == "" {
				rawStr = fmt.Sprintf("%d", attr.Raw.Value)
			}
			detail.Attributes = append(detail.Attributes, SmartAttribute{
				ID:        attr.ID,
				Name:      attr.Name,
				Value:     attr.Value,
				Worst:     attr.Worst,
				Threshold: attr.Thresh,
				RawString: rawStr,
				Status:    status,
			})
		}
	}

	if raw.NvmeSmartLog != nil {
		nv := raw.NvmeSmartLog
		used := nv.PercentageUsed
		detail.PercentageUsed = &used
		if detail.TemperatureC == nil && nv.Temperature > 0 {
			t := nv.Temperature
			detail.TemperatureC = &t
		}
		if detail.PowerOnHours == nil {
			h := nv.PowerOnHours
			detail.PowerOnHours = &h
		}
		if detail.PowerCycles == nil {
			c := nv.PowerCycles
			detail.PowerCycles = &c
		}

		warnStatus := "ok"
		if nv.CriticalWarning > 0 {
			warnStatus = "failed"
		}
		mediaStatus := "ok"
		if nv.MediaErrors > 0 {
			mediaStatus = "warning"
		}
		spareStatus := "ok"
		if nv.AvailableSpare <= nv.AvailableSpareThreshold {
			spareStatus = "warning"
		}
		detail.Attributes = append(detail.Attributes,
			SmartAttribute{ID: 1, Name: "Critical Warning", Value: nv.CriticalWarning, RawString: fmt.Sprintf("%d", nv.CriticalWarning), Status: warnStatus},
			SmartAttribute{ID: 2, Name: "Temperature", Value: nv.Temperature, RawString: fmt.Sprintf("%d °C", nv.Temperature), Status: "ok"},
			SmartAttribute{ID: 3, Name: "Available Spare", Value: nv.AvailableSpare, Threshold: nv.AvailableSpareThreshold, RawString: fmt.Sprintf("%d%%", nv.AvailableSpare), Status: spareStatus},
			SmartAttribute{ID: 4, Name: "Percentage Used", Value: nv.PercentageUsed, RawString: fmt.Sprintf("%d%%", nv.PercentageUsed), Status: "ok"},
			SmartAttribute{ID: 5, Name: "Power On Hours", Value: int(nv.PowerOnHours), RawString: fmt.Sprintf("%d h", nv.PowerOnHours), Status: "ok"},
			SmartAttribute{ID: 6, Name: "Power Cycles", Value: int(nv.PowerCycles), RawString: fmt.Sprintf("%d", nv.PowerCycles), Status: "ok"},
			SmartAttribute{ID: 7, Name: "Unsafe Shutdowns", Value: int(nv.UnsafeShutdowns), RawString: fmt.Sprintf("%d", nv.UnsafeShutdowns), Status: "ok"},
			SmartAttribute{ID: 8, Name: "Media and Data Integrity Errors", Value: int(nv.MediaErrors), RawString: fmt.Sprintf("%d", nv.MediaErrors), Status: mediaStatus},
		)
	}

	hasData := detail.Passed != nil || len(detail.Attributes) > 0 || detail.Model != ""
	if !hasData && len(errMsgs) > 0 {
		detail.Available = false
		detail.Message = strings.Join(errMsgs, " / ")
		return detail, nil
	}

	detail.Available = hasData
	if !detail.Available {
		detail.Message = "이 드라이브는 S.M.A.R.T. 데이터를 제공하지 않거나 읽기 권한이 필요합니다."
	}
	return detail, nil
}
