package sysadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/httputil"
)

type FirewallRule struct {
	Number  int    `json:"number"`
	To      string `json:"to"`
	Action  string `json:"action"`
	From    string `json:"from"`
	Comment string `json:"comment"`
}

type FirewallStatus struct {
	Available       bool           `json:"available"`
	Active          bool           `json:"active"`
	DefaultIncoming string         `json:"defaultIncoming"`
	DefaultOutgoing string         `json:"defaultOutgoing"`
	Rules           []FirewallRule `json:"rules"`
	Reason          string         `json:"reason,omitempty"`
}

var (
	ufwNumberedLineRe = regexp.MustCompile(`^\[\s*(\d+)\]\s+(.+?)\s{2,}(ALLOW IN|DENY IN|REJECT IN|LIMIT IN|ALLOW OUT|DENY OUT|REJECT OUT|ALLOW|DENY|REJECT|LIMIT)\s+(.+)$`)
	ufwDefaultRe      = regexp.MustCompile(`(?i)Default:\s*([a-z]+)\s*\(incoming\),\s*([a-z]+)\s*\(outgoing\)`)
	validPortSpecRe   = regexp.MustCompile(`^\d{1,5}(:\d{1,5})?$`)
	validCommentRe    = regexp.MustCompile(`^[a-zA-Z0-9가-힣 _.\-/()]{1,64}$`)
)

func parseUFWVerbose(raw string) (active bool, defIn string, defOut string) {
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "status:") {
			val := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "Status:")))
			val = strings.TrimSpace(strings.TrimPrefix(val, "status:"))
			active = strings.HasPrefix(val, "active")
		}
		if m := ufwDefaultRe.FindStringSubmatch(trimmed); len(m) == 3 {
			defIn = strings.ToLower(m[1])
			defOut = strings.ToLower(m[2])
		}
	}
	return active, defIn, defOut
}

func parseUFWNumbered(raw string) []FirewallRule {
	rules := make([]FirewallRule, 0)
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		m := ufwNumberedLineRe.FindStringSubmatch(trimmed)
		if len(m) != 5 {
			continue
		}
		num, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		to := strings.TrimSpace(m[2])
		action := strings.TrimSpace(m[3])
		fromPart := strings.TrimSpace(m[4])
		comment := ""
		if idx := strings.Index(fromPart, "#"); idx != -1 {
			comment = strings.TrimSpace(fromPart[idx+1:])
			fromPart = strings.TrimSpace(fromPart[:idx])
		}
		rules = append(rules, FirewallRule{
			Number:  num,
			To:      to,
			Action:  action,
			From:    fromPart,
			Comment: comment,
		})
	}
	return rules
}

func (s *Service) inspectFirewall() FirewallStatus {
	if runtime.GOOS != "linux" {
		return FirewallStatus{
			Available: false,
			Rules:     []FirewallRule{},
			Reason:    "UFW 방화벽 관리는 Ubuntu/Linux 서버 환경에서 사용할 수 있습니다.",
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	verboseOut, err := runPrivileged(ctx, "ufw", "status", "verbose")
	if err != nil {
		msg := strings.TrimSpace(string(verboseOut))
		if msg == "" {
			msg = err.Error()
		}
		if strings.Contains(strings.ToLower(msg), "password is required") || strings.Contains(strings.ToLower(msg), "need to be root") {
			msg = "UFW 조회 권한이 없습니다. 서버 계정에 NOPASSWD sudo(ufw) 권한을 설정하거나 root 서비스로 실행하세요."
		}
		return FirewallStatus{
			Available: false,
			Rules:     []FirewallRule{},
			Reason:    msg,
		}
	}

	active, defIn, defOut := parseUFWVerbose(string(verboseOut))
	rules := []FirewallRule{}
	if active {
		numOut, numErr := runPrivileged(ctx, "ufw", "status", "numbered")
		if numErr == nil {
			rules = parseUFWNumbered(string(numOut))
		}
	}

	return FirewallStatus{
		Available:       true,
		Active:          active,
		DefaultIncoming: defIn,
		DefaultOutgoing: defOut,
		Rules:           rules,
	}
}

func (s *Service) handleFirewallStatus(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, s.inspectFirewall())
}

func (s *Service) handleFirewallToggle(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "linux" {
		httputil.WriteError(w, http.StatusBadRequest, "UFW 방화벽은 Linux 서버에서만 제어할 수 있습니다.")
		return
	}
	var req struct {
		Enable bool `json:"enable"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	var out []byte
	var err error
	if req.Enable {
		out, err = runPrivileged(ctx, "ufw", "--force", "enable")
	} else {
		out, err = runPrivileged(ctx, "ufw", "disable")
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "UFW 상태 변경 실패: "+strings.TrimSpace(string(out)))
		return
	}

	actionLabel := "방화벽 비활성화"
	if req.Enable {
		actionLabel = "방화벽 활성화"
	}
	s.logAudit(r, "security", actionLabel, "ufw", strings.TrimSpace(string(out)))
	httputil.WriteJSON(w, http.StatusOK, s.inspectFirewall())
}

func validatePortSpec(port string) bool {
	if !validPortSpecRe.MatchString(port) {
		return false
	}
	parts := strings.Split(port, ":")
	prev := 0
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return false
		}
		if prev > 0 && n < prev {
			return false
		}
		prev = n
	}
	return true
}

func validateSourceSpec(src string) bool {
	if src == "" || strings.EqualFold(src, "any") {
		return true
	}
	if ip := net.ParseIP(src); ip != nil {
		return true
	}
	if _, _, err := net.ParseCIDR(src); err == nil {
		return true
	}
	return false
}

func (s *Service) handleFirewallAddRule(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "linux" {
		httputil.WriteError(w, http.StatusBadRequest, "UFW 방화벽은 Linux 서버에서만 제어할 수 있습니다.")
		return
	}
	var req struct {
		Action   string `json:"action"`   // "allow" | "deny" | "reject"
		Port     string `json:"port"`     // "8080" or "8000:8010"
		Protocol string `json:"protocol"` // "tcp" | "udp" | "any"
		From     string `json:"from"`     // "" / "any" / IP / CIDR
		Comment  string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "allow" && action != "deny" && action != "reject" {
		httputil.WriteError(w, http.StatusBadRequest, "동작은 allow, deny, reject 중 하나여야 합니다.")
		return
	}
	port := strings.TrimSpace(req.Port)
	if !validatePortSpec(port) {
		httputil.WriteError(w, http.StatusBadRequest, "포트는 1~65535 숫자 또는 범위(예: 8000:8010)여야 합니다.")
		return
	}
	proto := strings.ToLower(strings.TrimSpace(req.Protocol))
	if proto == "" {
		proto = "tcp"
	}
	if proto != "tcp" && proto != "udp" && proto != "any" {
		httputil.WriteError(w, http.StatusBadRequest, "프로토콜은 tcp, udp, any 중 하나여야 합니다.")
		return
	}
	if strings.Contains(port, ":") && proto == "any" {
		httputil.WriteError(w, http.StatusBadRequest, "포트 범위 규칙은 tcp 또는 udp 프로토콜을 지정해야 합니다.")
		return
	}
	from := strings.TrimSpace(req.From)
	if !validateSourceSpec(from) {
		httputil.WriteError(w, http.StatusBadRequest, "출발지 IP 또는 CIDR 형식이 올바르지 않습니다.")
		return
	}
	comment := strings.TrimSpace(req.Comment)
	if comment != "" && !validCommentRe.MatchString(comment) {
		httputil.WriteError(w, http.StatusBadRequest, "메모에 허용되지 않은 문자가 포함되어 있습니다.")
		return
	}

	args := []string{action}
	if from != "" && !strings.EqualFold(from, "any") {
		args = append(args, "from", from, "to", "any", "port", port)
		if proto != "any" {
			args = append(args, "proto", proto)
		}
	} else {
		if proto == "any" {
			args = append(args, port)
		} else {
			args = append(args, fmt.Sprintf("%s/%s", port, proto))
		}
	}
	if comment != "" {
		args = append(args, "comment", comment)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	out, err := runPrivileged(ctx, "ufw", args...)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "방화벽 규칙 추가 실패: "+strings.TrimSpace(string(out)))
		return
	}

	s.logAudit(r, "security", "방화벽 규칙 추가", port+"/"+proto, fmt.Sprintf("%s from=%s %s", action, from, comment))
	httputil.WriteJSON(w, http.StatusCreated, s.inspectFirewall())
}

func (s *Service) handleFirewallDeleteRule(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "linux" {
		httputil.WriteError(w, http.StatusBadRequest, "UFW 방화벽은 Linux 서버에서만 제어할 수 있습니다.")
		return
	}
	num, err := strconv.Atoi(chi.URLParam(r, "number"))
	if err != nil || num <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 규칙 번호가 아닙니다.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	out, err := runPrivileged(ctx, "ufw", "--force", "delete", strconv.Itoa(num))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "방화벽 규칙 삭제 실패: "+strings.TrimSpace(string(out)))
		return
	}

	s.logAudit(r, "security", "방화벽 규칙 삭제", fmt.Sprintf("#%d", num), strings.TrimSpace(string(out)))
	httputil.WriteJSON(w, http.StatusOK, s.inspectFirewall())
}
