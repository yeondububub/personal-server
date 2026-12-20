package server

import (
	"io"
	"io/fs"
	"net/http"
	"runtime"
	"runtime/metrics"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"personal-server/internal/auth"
	"personal-server/internal/automation"
	"personal-server/internal/config"
	"personal-server/internal/docker"
	"personal-server/internal/files"
	"personal-server/internal/httputil"
	"personal-server/internal/logs"
	"personal-server/internal/media"
	"personal-server/internal/monitor"
	"personal-server/internal/mounts"
	"personal-server/internal/notifications"
	"personal-server/internal/settings"
	"personal-server/internal/share"
	"personal-server/internal/storage"
	"personal-server/internal/sysadmin"
	"personal-server/internal/terminal"
	"personal-server/internal/wargame"
	"personal-server/internal/workspace"
)

type Dependencies struct {
	Config   config.Config
	Auth     *auth.Service
	Jail     *files.Jail
	Files    *files.Handler
	Media    *media.Handler
	Share    *share.Handler
	Mounts   *mounts.Service
	Wargame  *wargame.Service
	Monitor  *monitor.Service
	Terminal *terminal.Handler
	Docker   *docker.Service
	Settings      *settings.Service
	Storage       *storage.Service
	Notifications *notifications.Service
	Logs          *logs.Service
	SysAdmin      *sysadmin.Service
	Automation    *automation.Service
	Workspace     *workspace.Service
	WebDist       fs.FS
	Started  time.Time
}

func NewPublicRouter(deps Dependencies) http.Handler {
	tier := "public"
	if deps.Config.Server.AllowPublicAdmin {
		tier = "private"
	}
	return buildRouter(deps, tier)
}

func NewPrivateRouter(deps Dependencies) http.Handler {
	return buildRouter(deps, "private")
}

func buildRouter(deps Dependencies, accessTier string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{
				"status":     "ok",
				"accessTier": accessTier,
			})
		})

		api.Post("/auth/login", deps.Auth.HandleLogin(accessTier))
		api.Post("/auth/logout", deps.Auth.HandleLogout)
		api.Get("/auth/me", deps.Auth.HandleMe(accessTier))

		api.Mount("/public/shares", deps.Share.PublicRoutes())
		api.Mount("/public/requests", deps.Share.PublicRequestRoutes())
		if deps.Settings != nil {
			api.Mount("/public/settings", deps.Settings.PublicRoutes())
		}

		api.Group(func(authed chi.Router) {
			authed.Use(deps.Auth.RequireAuth)
			authed.Post("/auth/password", deps.Auth.HandleChangePassword)
			authed.Get("/auth/sessions", deps.Auth.HandleListSessions)
			authed.Delete("/auth/sessions", deps.Auth.HandleRevokeOtherSessions)
			authed.Delete("/auth/sessions/{id}", deps.Auth.HandleRevokeSession)
			authed.Get("/auth/login-history", deps.Auth.HandleLoginHistory)
			authed.Get("/auth/totp", deps.Auth.HandleTOTPStatus)
			authed.Post("/auth/totp/setup", deps.Auth.HandleTOTPSetup)
			authed.Post("/auth/totp/enable", deps.Auth.HandleTOTPEnable)
			authed.Post("/auth/totp/disable", deps.Auth.HandleTOTPDisable)
			authed.Mount("/files", deps.Files.Routes(accessTier))
			authed.Mount("/media", deps.Media.Routes(accessTier))
			authed.Mount("/shares", deps.Share.AdminRoutesForTier(accessTier))
			if deps.Monitor != nil {
				authed.Mount("/monitor", deps.Monitor.Routes(accessTier))
			}
			if deps.Workspace != nil {
				authed.Mount("/notes", deps.Workspace.NoteRoutes())
				authed.Mount("/bookmarks", deps.Workspace.BookmarkRoutes(deps.Auth.RequireAdmin))
			}
			authed.Mount("/users", deps.Auth.AdminUserRoutes())
			authed.Group(func(adminOnly chi.Router) {
				adminOnly.Use(deps.Auth.RequireAdmin)
				if deps.Storage != nil {
					adminOnly.Mount("/storage", deps.Storage.Routes())
				}
				if deps.Notifications != nil {
					adminOnly.Mount("/notifications", deps.Notifications.Routes())
				}
				if deps.Settings != nil {
					adminOnly.Mount("/settings", deps.Settings.AdminRoutes())
				}
				if deps.Logs != nil {
					adminOnly.Mount("/logs", deps.Logs.Routes())
				}
				if deps.SysAdmin != nil {
					adminOnly.Mount("/sysadmin", deps.SysAdmin.Routes(accessTier))
				}
				if deps.Media != nil {
					adminOnly.Mount("/media/cache", deps.Media.AdminCacheRoutes())
				}
				if deps.Automation != nil {
					adminOnly.Mount("/automation", deps.Automation.Routes(accessTier))
				}
			})
			authed.Get("/system/summary", handleSystemSummary(deps, accessTier))
			authed.Get("/system/info", handleSystemInfo(deps, accessTier))

			if accessTier == "private" {
				authed.Group(func(privAdmin chi.Router) {
					privAdmin.Use(deps.Auth.RequireAdmin)
					if deps.Mounts != nil {
						privAdmin.Mount("/mounts", deps.Mounts.Routes())
					}
					if deps.Wargame != nil {
						privAdmin.Mount("/wargames", deps.Wargame.Routes())
					}
					if deps.Terminal != nil {
						privAdmin.Mount("/terminal", deps.Terminal.Routes())
					}
					if deps.Docker != nil {
						privAdmin.Mount("/docker", deps.Docker.Routes())
					}
				})
				authed.Get("/private/capabilities", func(w http.ResponseWriter, _ *http.Request) {
					httputil.WriteJSON(w, http.StatusOK, map[string]any{
						"mountsEnabled":   true,
						"wargameEnabled":  true,
						"terminalEnabled": true,
						"dockerEnabled":   true,
						"phase":           4,
					})
				})
			}
		})
	})

	spaHandler := makeSPAHandler(deps.WebDist)
	r.NotFound(spaHandler)
	return r
}

func readHeapObjectsBytes() uint64 {
	samples := [1]metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(samples[:])
	if samples[0].Value.Kind() == metrics.KindUint64 {
		return samples[0].Value.Uint64()
	}
	return 0
}

func handleSystemSummary(deps Dependencies, accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		type diskStat struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			TotalBytes uint64 `json:"totalBytes"`
			FreeBytes  uint64 `json:"freeBytes"`
		}
		var storageDisks []monitor.DiskStat
		var appMemoryBytes uint64
		if deps.Monitor != nil {
			snap := deps.Monitor.Snapshot(accessTier)
			storageDisks = snap.Disks
			appMemoryBytes = snap.AppMemoryBytes
		} else {
			storageDisks = monitor.CollectStorageDisks()
			appMemoryBytes = readHeapObjectsBytes()
		}
		disks := make([]diskStat, 0, len(storageDisks))
		for _, d := range storageDisks {
			disks = append(disks, diskStat{
				ID:         d.ID,
				Name:       d.Name,
				TotalBytes: d.TotalBytes,
				FreeBytes:  d.FreeBytes,
			})
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"accessTier":     accessTier,
			"goOS":           runtime.GOOS,
			"goArch":         runtime.GOARCH,
			"cpuCores":       runtime.NumCPU(),
			"uptimeSeconds":  int64(time.Since(deps.Started).Seconds()),
			"appMemoryBytes": appMemoryBytes,
			"disks":          disks,
		})
	}
}

func makeSPAHandler(webDist fs.FS) http.HandlerFunc {
	fileServer := http.FileServer(http.FS(webDist))
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			httputil.WriteError(w, http.StatusNotFound, "존재하지 않는 API 경로입니다.")
			return
		}
		cleanPath := strings.TrimPrefix(r.URL.Path, "/")
		if cleanPath != "" {
			if f, err := webDist.Open(cleanPath); err == nil {
				stat, statErr := f.Stat()
				_ = f.Close()
				if statErr == nil && !stat.IsDir() {
					if strings.HasPrefix(cleanPath, "assets/") {
						w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
					}
					fileServer.ServeHTTP(w, r)
					return
				}
			}
		}

		idx, err := webDist.Open("index.html")
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("프론트엔드 정적 빌드(web/dist)가 아직 준비되지 않았습니다. `make build`를 먼저 실행하세요."))
			return
		}
		defer func() { _ = idx.Close() }()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, idx)
	}
}
