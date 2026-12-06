package sysadmin

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/httputil"
)

type AuditFunc func(r *http.Request, category, action, target, detail string)

type Service struct {
	auditFn AuditFunc
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) SetAuditLogger(fn AuditFunc) {
	s.auditFn = fn
}

func (s *Service) logAudit(r *http.Request, category, action, target, detail string) {
	if s.auditFn != nil {
		s.auditFn(r, category, action, target, detail)
	}
}

func (s *Service) Routes(accessTier string) chi.Router {
	r := chi.NewRouter()
	r.Get("/network", s.handleNetworkStatus)
	r.Get("/firewall", s.handleFirewallStatus)
	r.Post("/firewall/toggle", s.requirePrivate(accessTier, s.handleFirewallToggle))
	r.Post("/firewall/rules", s.requirePrivate(accessTier, s.handleFirewallAddRule))
	r.Delete("/firewall/rules/{number}", s.requirePrivate(accessTier, s.handleFirewallDeleteRule))
	r.Get("/services", s.handleListServices)
	r.Post("/services/{unit}/action", s.requirePrivate(accessTier, s.handleServiceAction))
	r.Get("/services/{unit}/logs", s.handleServiceLogs)
	return r
}

func (s *Service) requirePrivate(accessTier string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if accessTier != "private" {
			httputil.WriteError(w, http.StatusForbidden, "이 작업은 내부망(Private/Tailscale) 접속에서만 수행할 수 있습니다.")
			return
		}
		next(w, r)
	}
}

// runPrivileged executes a binary directly if running as root, or via `sudo -n` if non-root.
func runPrivileged(ctx context.Context, binary string, args ...string) ([]byte, error) {
	binPath, err := exec.LookPath(binary)
	if err != nil {
		return nil, err
	}
	if os.Geteuid() == 0 {
		cmd := exec.CommandContext(ctx, binPath, args...)
		return cmd.CombinedOutput()
	}
	sudoPath, err := exec.LookPath("sudo")
	if err != nil {
		cmd := exec.CommandContext(ctx, binPath, args...)
		return cmd.CombinedOutput()
	}
	sudoArgs := append([]string{"-n", binPath}, args...)
	cmd := exec.CommandContext(ctx, sudoPath, sudoArgs...)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil && strings.Contains(strings.ToLower(string(out)), "password is required") {
		// Fallback to unprivileged attempt for read-only commands where allowed.
		directCmd := exec.CommandContext(ctx, binPath, args...)
		if directOut, directErr := directCmd.CombinedOutput(); directErr == nil {
			return directOut, nil
		}
	}
	return out, runErr
}

func runCommandWithTimeout(timeout time.Duration, binary string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	binPath, err := exec.LookPath(binary)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, binPath, args...)
	return cmd.CombinedOutput()
}
