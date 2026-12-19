package media

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"personal-server/internal/httputil"
)

func isRasterImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp":
		return true
	default:
		return false
	}
}

func thumbnailCacheKey(realPath string, modTime time.Time, size int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", realPath, modTime.UnixNano(), size)))
	return hex.EncodeToString(sum[:])
}

func generateThumbnail(ctx context.Context, realPath, outPath string) error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}

	suffix := make([]byte, 6)
	_, _ = rand.Read(suffix)
	tmpPath := outPath + "." + hex.EncodeToString(suffix) + ".tmp.jpg"
	defer func() { _ = os.Remove(tmpPath) }()

	runFFmpeg := func(args ...string) bool {
		cmdCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		err := exec.CommandContext(cmdCtx, "ffmpeg", args...).Run()
		if err != nil {
			return false
		}
		st, statErr := os.Stat(tmpPath)
		return statErr == nil && st.Size() > 0
	}

	if isRasterImageExt(filepath.Ext(realPath)) {
		if !runFFmpeg("-y", "-i", realPath, "-frames:v", "1", "-vf", "scale=min(360\\,iw):-1", "-q:v", "5", tmpPath) {
			return fmt.Errorf("ffmpeg image thumbnail generation failed")
		}
		return os.Rename(tmpPath, outPath)
	}

	runAt := func(seek string) bool {
		return runFFmpeg(
			"-y",
			"-ss", seek,
			"-i", realPath,
			"-frames:v", "1",
			"-vf", "scale=min(360\\,iw):-1",
			"-q:v", "5",
			tmpPath,
		)
	}

	if !runAt("5") && !runAt("0") {
		return fmt.Errorf("ffmpeg thumbnail extraction failed")
	}
	return os.Rename(tmpPath, outPath)
}

func (h *Handler) handleThumbnail(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rootID := r.URL.Query().Get("root")
		rel := r.URL.Query().Get("path")
		if !h.requireRead(w, r, rootID) {
			return
		}

		realPath, _, err := h.jail.ResolveExistingForTier(rootID, rel, accessTier)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		st, err := os.Stat(realPath)
		if err != nil || st.IsDir() {
			httputil.WriteError(w, http.StatusNotFound, "파일을 찾을 수 없습니다.")
			return
		}

		ext := strings.ToLower(filepath.Ext(realPath))
		if ext == ".svg" {
			f, openErr := os.Open(realPath)
			if openErr != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "이미지를 열 수 없습니다.")
				return
			}
			defer func() { _ = f.Close() }()
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			http.ServeContent(w, r, st.Name(), st.ModTime(), f)
			return
		}

		cachePath := filepath.Join(h.thumbsDir, thumbnailCacheKey(realPath, st.ModTime(), st.Size())+".jpg")
		if cached, statErr := os.Stat(cachePath); statErr != nil || cached.Size() == 0 {
			select {
			case h.thumbSem <- struct{}{}:
				defer func() { <-h.thumbSem }()
			case <-r.Context().Done():
				return
			}
			// Re-check cache in case another request just generated it while we waited.
			if cached, statErr := os.Stat(cachePath); statErr != nil || cached.Size() == 0 {
				if genErr := generateThumbnail(r.Context(), realPath, cachePath); genErr != nil {
					// For raster images, fall back to serving the original image if ffmpeg is unavailable.
					if isRasterImageExt(ext) {
						f, openErr := os.Open(realPath)
						if openErr == nil {
							defer func() { _ = f.Close() }()
							w.Header().Set("Cache-Control", "public, max-age=86400")
							http.ServeContent(w, r, st.Name(), st.ModTime(), f)
							return
						}
					}
					httputil.WriteError(w, http.StatusInternalServerError, "썸네일 생성에 실패했습니다.")
					return
				}
			}
		}

		f, err := os.Open(cachePath)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "썸네일을 열 수 없습니다.")
			return
		}
		defer func() { _ = f.Close() }()

		cst, err := f.Stat()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "썸네일을 읽을 수 없습니다.")
			return
		}

		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeContent(w, r, filepath.Base(cachePath), cst.ModTime(), f)
	}
}

const (
	thumbnailMaxAge     = 30 * 24 * time.Hour
	thumbnailTempMaxAge = 1 * time.Hour
)

type CacheStats struct {
	ThumbFiles int   `json:"thumbFiles"`
	ThumbBytes int64 `json:"thumbBytes"`
	HlsBytes   int64 `json:"hlsBytes"`
}

func dirStats(root string) (fileCount int, totalBytes int64) {
	if strings.TrimSpace(root) == "" {
		return 0, 0
	}
	_ = filepath.WalkDir(root, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, infoErr := d.Info(); infoErr == nil {
			fileCount++
			totalBytes += info.Size()
		}
		return nil
	})
	return fileCount, totalBytes
}

func (h *Handler) CleanupStaleThumbnails(maxAge time.Duration) {
	if strings.TrimSpace(h.thumbsDir) == "" {
		return
	}
	entries, err := os.ReadDir(h.thumbsDir)
	if err != nil {
		return
	}
	now := time.Now()
	cutoff := now.Add(-maxAge)
	tmpCutoff := now.Add(-thumbnailTempMaxAge)
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		info, infoErr := ent.Info()
		if infoErr != nil {
			continue
		}
		name := ent.Name()
		if strings.HasSuffix(name, ".tmp.jpg") {
			if info.ModTime().Before(tmpCutoff) {
				_ = os.Remove(filepath.Join(h.thumbsDir, name))
			}
			continue
		}
		if strings.HasSuffix(name, ".jpg") && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(h.thumbsDir, name))
		}
	}
}

func (h *Handler) startThumbnailCleanup(ctx context.Context) {
	h.thumbBgOnce.Do(func() {
		h.CleanupStaleThumbnails(thumbnailMaxAge)
		go func() {
			ticker := time.NewTicker(6 * time.Hour)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					h.CleanupStaleThumbnails(thumbnailMaxAge)
				}
			}
		}()
	})
}

func (h *Handler) CacheStats() CacheStats {
	thumbFiles, thumbBytes := dirStats(h.thumbsDir)
	_, hlsBytes := dirStats(h.hlsDir)
	return CacheStats{
		ThumbFiles: thumbFiles,
		ThumbBytes: thumbBytes,
		HlsBytes:   hlsBytes,
	}
}

func (h *Handler) ClearThumbnailCache() (deletedFiles int, freedBytes int64) {
	if strings.TrimSpace(h.thumbsDir) == "" {
		return 0, 0
	}
	entries, err := os.ReadDir(h.thumbsDir)
	if err != nil {
		return 0, 0
	}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		full := filepath.Join(h.thumbsDir, ent.Name())
		var sz int64
		if info, infoErr := ent.Info(); infoErr == nil {
			sz = info.Size()
		}
		if os.Remove(full) == nil {
			deletedFiles++
			freedBytes += sz
		}
	}
	return deletedFiles, freedBytes
}

func (h *Handler) handleCacheStats(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, h.CacheStats())
}

func (h *Handler) handleClearThumbnailCache(w http.ResponseWriter, r *http.Request) {
	deleted, freed := h.ClearThumbnailCache()
	if h.auditFn != nil {
		h.auditFn(r, "system", "썸네일 캐시 정리", "data/cache/thumbs", fmt.Sprintf("%d개 삭제 (%d bytes)", deleted, freed))
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"deletedFiles": deleted,
		"freedBytes":   freed,
	})
}
