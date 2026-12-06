package sysadmin

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/httputil"
)

type SystemdUnit struct {
	Unit        string `json:"unit"`
	Load        string `json:"load"`
	Active      string `json:"active"`
	Sub         string `json:"sub"`
	Description string `json:"description"`
	Important   bool   `json:"important"`
	Protected   bool   `json:"protected"`
}

var (
	validUnitRe = regexp.MustCompile(`^[a-zA-Z0-9@_.-]{1,128}$`)

	importantUnits = map[string]bool{
		"personal-server.service": true,
		"docker.service":          true,
		"containerd.service":      true,
		"ssh.service":             true,
		"sshd.service":            true,
		"nginx.service":           true,
		"caddy.service":           true,
		"tailscaled.service":      true,
		"ufw.service":             true,
		"cron.service":            true,
		"postgresql.service":      true,
		"mariadb.service":         true,
		"mysql.service":           true,
		"redis-server.service":    true,
		"smbd.service":            true,
		"fail2ban.service":        true,
	}

	protectedStopUnits = map[string]bool{
		"personal-server.service": true,
		"ssh.service":             true,
		"sshd.service":            true,
	}
)

func parseSystemctlUnits(raw string) []SystemdUnit {
	units := make([]SystemdUnit, 0)
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 4 {
			continue
		}
		unitName := fields[0]
		if !strings.HasSuffix(unitName, ".service") {
			continue
		}
		desc := ""
		if len(fields) > 4 {
			desc = strings.Join(fields[4:], " ")
		}
		units = append(units, SystemdUnit{
			Unit:        unitName,
			Load:        fields[1],
			Active:      fields[2],
			Sub:         fields[3],
			Description: desc,
			Important:   importantUnits[unitName],
			Protected:   protectedStopUnits[unitName],
		})
	}

	sort.Slice(units, func(i, j int) bool {
		if units[i].Important != units[j].Important {
			return units[i].Important
		}
		if (units[i].Active == "active") != (units[j].Active == "active") {
			return units[i].Active == "active"
		}
		return units[i].Unit < units[j].Unit
	})

	return units
}

func normalizeUnitName(raw string) (string, bool) {
	u := strings.TrimSpace(raw)
	if !validUnitRe.MatchString(u) || strings.Contains(u, "..") {
		return "", false
	}
	if !strings.HasSuffix(u, ".service") {
		u += ".service"
	}
	return u, true
}

func (s *Service) handleListServices(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "linux" {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"available": false,
			"units":     []SystemdUnit{},
			"reason":    "systemd 서비스 관리는 Ubuntu/Linux 서버 환경에서 사용할 수 있습니다.",
		})
		return
	}

	raw, err := runCommandWithTimeout(5*time.Second, "systemctl", "list-units", "--type=service", "--all", "--no-pager", "--no-legend", "--plain")
	if err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"available": false,
			"units":     []SystemdUnit{},
			"reason":    "systemctl 실행 실패: " + strings.TrimSpace(string(raw)),
		})
		return
	}

	units := parseSystemctlUnits(string(raw))
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	onlyActive := r.URL.Query().Get("onlyActive") == "true"

	filtered := make([]SystemdUnit, 0, len(units))
	for _, u := range units {
		if onlyActive && u.Active != "active" {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(u.Unit), q) && !strings.Contains(strings.ToLower(u.Description), q) {
			continue
		}
		filtered = append(filtered, u)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"available": true,
		"units":     filtered,
	})
}

func (s *Service) handleServiceAction(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "linux" {
		httputil.WriteError(w, http.StatusBadRequest, "systemd 제어는 Linux 서버에서만 사용할 수 있습니다.")
		return
	}
	unit, ok := normalizeUnitName(chi.URLParam(r, "unit"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 서비스 이름이 아닙니다.")
		return
	}

	var req struct {
		Action string `json:"action"` // "start" | "stop" | "restart" | "reload"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "start", "stop", "restart", "reload":
	default:
		httputil.WriteError(w, http.StatusBadRequest, "지원하지 않는 작업입니다 (start, stop, restart, reload).")
		return
	}

	if action == "stop" && protectedStopUnits[unit] {
		httputil.WriteError(w, http.StatusForbidden, "접속 유지를 위해 핵심 서비스("+unit+")는 중지할 수 없습니다. 재시작만 허용됩니다.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	out, err := runPrivileged(ctx, "systemctl", action, unit)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		if strings.Contains(strings.ToLower(msg), "password is required") {
			msg = "systemctl 제어 권한이 없습니다. 서버 계정에 NOPASSWD sudo(systemctl) 권한을 설정하세요."
		}
		httputil.WriteError(w, http.StatusInternalServerError, "서비스 제어 실패: "+msg)
		return
	}

	s.logAudit(r, "system", "서비스 "+action, unit, strings.TrimSpace(string(out)))
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "unit": unit, "action": action})
}

func (s *Service) handleServiceLogs(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "linux" {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"unit":  chi.URLParam(r, "unit"),
			"lines": []string{"journalctl 로그는 Ubuntu/Linux 서버 환경에서 확인할 수 있습니다."},
		})
		return
	}
	unit, ok := normalizeUnitName(chi.URLParam(r, "unit"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 서비스 이름이 아닙니다.")
		return
	}
	lines := 100
	if rawN := strings.TrimSpace(r.URL.Query().Get("lines")); rawN != "" {
		if n, err := strconv.Atoi(rawN); err == nil {
			if n < 20 {
				n = 20
			}
			if n > 500 {
				n = 500
			}
			lines = n
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	out, err := runPrivileged(ctx, "journalctl", "-u", unit, "-n", strconv.Itoa(lines), "--no-pager", "-o", "short-iso")
	if err != nil {
		// Try without sudo (often readable if user is in systemd-journal group).
		fallbackOut, fallbackErr := runCommandWithTimeout(5*time.Second, "journalctl", "-u", unit, "-n", strconv.Itoa(lines), "--no-pager", "-o", "short-iso")
		if fallbackErr != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "journalctl 로그 조회 실패: "+strings.TrimSpace(string(out)))
			return
		}
		out = fallbackOut
	}

	logLines := make([]string, 0)
	for _, l := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if l != "" {
			logLines = append(logLines, l)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"unit":  unit,
		"lines": logLines,
	})
}
