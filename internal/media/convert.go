package media

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/httputil"
)

type ConvertJobStatus string

const (
	ConvertQueued    ConvertJobStatus = "queued"
	ConvertRunning   ConvertJobStatus = "running"
	ConvertDone      ConvertJobStatus = "done"
	ConvertError     ConvertJobStatus = "error"
	ConvertCancelled ConvertJobStatus = "cancelled"
)

type ConvertJob struct {
	ID              string           `json:"id"`
	RootID          string           `json:"rootId"`
	SrcRelPath      string           `json:"srcRelPath"`
	DstRelPath      string           `json:"dstRelPath"`
	FileName        string           `json:"fileName"`
	DstFileName     string           `json:"dstFileName"`
	Status          ConvertJobStatus `json:"status"`
	Progress        int              `json:"progress"`
	HWAccel         string           `json:"hwAccel"` // "copy" | "vaapi" | "software"
	DurationSec     float64          `json:"durationSec"`
	OutTimeSec      float64          `json:"outTimeSec"`
	ReplaceOriginal bool             `json:"replaceOriginal"`
	Error           string           `json:"error,omitempty"`
	CreatedAt       int64            `json:"createdAt"`
	UpdatedAt       int64            `json:"updatedAt"`
}

type convertJobInternal struct {
	job    ConvertJob
	cancel context.CancelFunc
}

type ConvertManager struct {
	mu      sync.Mutex
	jobs    map[string]*convertJobInternal
	sem     chan struct{}
	baseCtx context.Context
}

func NewConvertManager() *ConvertManager {
	return &ConvertManager{
		jobs:    make(map[string]*convertJobInternal),
		sem:     make(chan struct{}, 1),
		baseCtx: context.Background(),
	}
}

func (m *ConvertManager) SetBaseContext(ctx context.Context) {
	m.mu.Lock()
	m.baseCtx = ctx
	m.mu.Unlock()
}

func BuildConvertFFmpegArgs(inputPath, outPath, vaapiDevice string, copyVideo, copyAudio bool) []string {
	return buildConvertFFmpegArgsMode(inputPath, outPath, vaapiDevice, false, copyVideo, copyAudio)
}

func buildConvertFFmpegArgsMode(inputPath, outPath, vaapiDevice string, hybridVAAPI, copyVideo, copyAudio bool) []string {
	args := []string{
		"-y",
		"-progress", "pipe:1",
		"-nostats",
		"-loglevel", "error",
	}

	if copyVideo {
		args = append(args, "-i", inputPath, "-map", "0:v:0", "-map", "0:a:0?", "-c:v", "copy")
	} else if vaapiDevice != "" && !hybridVAAPI {
		args = append(args,
			"-hwaccel", "vaapi",
			"-hwaccel_device", vaapiDevice,
			"-i", inputPath,
			"-map", "0:v:0", "-map", "0:a:0?",
			"-vf", "format=nv12,hwupload",
			"-c:v", "h264_vaapi",
			"-qp", "23",
		)
	} else if vaapiDevice != "" && hybridVAAPI {
		args = append(args,
			"-vaapi_device", vaapiDevice,
			"-i", inputPath,
			"-map", "0:v:0", "-map", "0:a:0?",
			"-vf", "format=nv12,hwupload",
			"-c:v", "h264_vaapi",
			"-qp", "23",
		)
	} else {
		args = append(args,
			"-i", inputPath,
			"-map", "0:v:0", "-map", "0:a:0?",
			"-c:v", "libx264",
			"-preset", "veryfast",
			"-crf", "23",
			"-pix_fmt", "yuv420p",
		)
	}

	if copyAudio {
		args = append(args, "-c:a", "copy")
	} else {
		args = append(args, "-c:a", "aac", "-b:a", "192k", "-ac", "2")
	}

	args = append(args, "-movflags", "+faststart", "-f", "mp4", outPath)
	return args
}

func parseFFmpegProgressSec(line string) (float64, bool) {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "out_time_us=") {
		raw := strings.TrimPrefix(line, "out_time_us=")
		if us, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); err == nil && us >= 0 {
			return float64(us) / 1_000_000.0, true
		}
	}
	if strings.HasPrefix(line, "out_time_ms=") {
		raw := strings.TrimPrefix(line, "out_time_ms=")
		if us, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); err == nil && us >= 0 {
			// FFmpeg's out_time_ms is actually microseconds in many builds.
			return float64(us) / 1_000_000.0, true
		}
	}
	return 0, false
}

func pickConvertedFileName(dirPath, origName string, replaceOriginal bool) string {
	ext := filepath.Ext(origName)
	stem := strings.TrimSuffix(origName, ext)
	if stem == "" {
		stem = origName
	}
	if replaceOriginal {
		return stem + ".mp4"
	}
	candidate := stem + " (H.264).mp4"
	if _, err := os.Stat(filepath.Join(dirPath, candidate)); errors.Is(err, os.ErrNotExist) {
		return candidate
	}
	for i := 2; i <= 99; i++ {
		name := fmt.Sprintf("%s (H.264 %d).mp4", stem, i)
		if _, err := os.Stat(filepath.Join(dirPath, name)); errors.Is(err, os.ErrNotExist) {
			return name
		}
	}
	return fmt.Sprintf("%s_h264_%d.mp4", stem, time.Now().Unix())
}

func generateConvertID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (m *ConvertManager) Get(id string) (ConvertJob, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.jobs[id]
	if !ok {
		return ConvertJob{}, false
	}
	return entry.job, true
}

func (m *ConvertManager) List() []ConvertJob {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ConvertJob, 0, len(m.jobs))
	for _, entry := range m.jobs {
		out = append(out, entry.job)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out
}

func (m *ConvertManager) Cancel(id string) bool {
	m.mu.Lock()
	entry, ok := m.jobs[id]
	if !ok {
		m.mu.Unlock()
		return false
	}
	if entry.job.Status != ConvertQueued && entry.job.Status != ConvertRunning {
		m.mu.Unlock()
		return false
	}
	cancel := entry.cancel
	entry.job.Status = ConvertCancelled
	entry.job.Error = "사용자 취소"
	entry.job.UpdatedAt = time.Now().Unix()
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return true
}

func (m *ConvertManager) pruneLocked() {
	if len(m.jobs) <= 30 {
		return
	}
	type pair struct {
		id string
		ts int64
	}
	var finished []pair
	for id, e := range m.jobs {
		if e.job.Status != ConvertQueued && e.job.Status != ConvertRunning {
			finished = append(finished, pair{id: id, ts: e.job.UpdatedAt})
		}
	}
	sort.Slice(finished, func(i, j int) bool { return finished[i].ts < finished[j].ts })
	for len(m.jobs) > 30 && len(finished) > 0 {
		delete(m.jobs, finished[0].id)
		finished = finished[1:]
	}
}

func (m *ConvertManager) Start(
	rootID, srcRelPath, srcRealPath string,
	probe ProbeResult,
	replaceOriginal bool,
	onComplete func(job ConvertJob),
) (ConvertJob, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return ConvertJob{}, errors.New("서버에 FFmpeg가 설치되어 있지 않아 변환할 수 없습니다.")
	}

	dirPath := filepath.Dir(srcRealPath)
	fileName := filepath.Base(srcRealPath)
	dstFileName := pickConvertedFileName(dirPath, fileName, replaceOriginal)
	dstRelPath := dstFileName
	if parent := filepath.Dir(srcRelPath); parent != "." && parent != "" {
		dstRelPath = filepath.ToSlash(filepath.Join(parent, dstFileName))
	}

	copyVideo := strings.EqualFold(probe.VideoCodec, "h264")
	copyAudio := strings.EqualFold(probe.AudioCodec, "aac")
	vaapiDev := ""
	hwAccel := "software"
	if copyVideo {
		hwAccel = "copy"
	} else if dev := DetectVAAPIDevice(); dev != "" {
		vaapiDev = dev
		hwAccel = "vaapi"
	}

	id := generateConvertID()
	now := time.Now().Unix()

	m.mu.Lock()
	baseCtx := m.baseCtx
	jobCtx, cancel := context.WithCancel(baseCtx)
	job := ConvertJob{
		ID:              id,
		RootID:          rootID,
		SrcRelPath:      srcRelPath,
		DstRelPath:      dstRelPath,
		FileName:        fileName,
		DstFileName:     dstFileName,
		Status:          ConvertQueued,
		Progress:        0,
		HWAccel:         hwAccel,
		DurationSec:     probe.DurationSec,
		ReplaceOriginal: replaceOriginal,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	m.jobs[id] = &convertJobInternal{job: job, cancel: cancel}
	m.pruneLocked()
	m.mu.Unlock()

	go m.runJob(jobCtx, id, srcRealPath, filepath.Join(dirPath, dstFileName), vaapiDev, copyVideo, copyAudio, onComplete)
	return job, nil
}

func (m *ConvertManager) updateJob(id string, fn func(*ConvertJob)) ConvertJob {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.jobs[id]
	if !ok {
		return ConvertJob{}
	}
	fn(&entry.job)
	entry.job.UpdatedAt = time.Now().Unix()
	return entry.job
}

func (m *ConvertManager) runFFmpegOnce(ctx context.Context, id string, args []string, durationSec float64) error {
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if sec, ok := parseFFmpegProgressSec(line); ok {
			m.updateJob(id, func(j *ConvertJob) {
				j.OutTimeSec = sec
				if durationSec > 0 {
					pct := int((sec / durationSec) * 100)
					if pct > 99 {
						pct = 99
					}
					if pct < 0 {
						pct = 0
					}
					j.Progress = pct
				}
			})
		}
	}

	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		errDetail := strings.TrimSpace(stderrBuf.String())
		if len(errDetail) > 220 {
			errDetail = errDetail[len(errDetail)-220:]
		}
		if errDetail != "" {
			return fmt.Errorf("%w: %s", err, errDetail)
		}
		return err
	}
	return nil
}

func (m *ConvertManager) runJob(
	ctx context.Context,
	id, srcRealPath, dstRealPath, vaapiDev string,
	copyVideo, copyAudio bool,
	onComplete func(job ConvertJob),
) {
	// Acquire single conversion slot or abort if cancelled while queued.
	select {
	case m.sem <- struct{}{}:
		defer func() { <-m.sem }()
	case <-ctx.Done():
		m.updateJob(id, func(j *ConvertJob) {
			j.Status = ConvertCancelled
			j.Error = "사용자 취소"
		})
		return
	}

	cur := m.updateJob(id, func(j *ConvertJob) {
		if j.Status == ConvertQueued {
			j.Status = ConvertRunning
		}
	})
	if cur.Status == ConvertCancelled {
		return
	}

	tempPath := filepath.Join(filepath.Dir(dstRealPath), fmt.Sprintf(".ps-convert-%s.mp4", id))
	defer func() {
		_ = os.Remove(tempPath)
	}()

	args := BuildConvertFFmpegArgs(srcRealPath, tempPath, vaapiDev, copyVideo, copyAudio)
	err := m.runFFmpegOnce(ctx, id, args, cur.DurationSec)

	// Tier 2: Hybrid VAAPI (CPU decode + iGPU h264_vaapi encode), handles 10-bit HEVC or unsupported HW decode.
	if err != nil && vaapiDev != "" && !copyVideo && ctx.Err() == nil {
		_ = os.Remove(tempPath)
		m.updateJob(id, func(j *ConvertJob) {
			j.HWAccel = "vaapi"
			j.Progress = 0
			j.OutTimeSec = 0
		})
		hybridArgs := buildConvertFFmpegArgsMode(srcRealPath, tempPath, vaapiDev, true, false, copyAudio)
		err = m.runFFmpegOnce(ctx, id, hybridArgs, cur.DurationSec)
	}

	// Tier 3: Fallback to software libx264 only if both VAAPI modes fail.
	if err != nil && vaapiDev != "" && !copyVideo && ctx.Err() == nil {
		_ = os.Remove(tempPath)
		m.updateJob(id, func(j *ConvertJob) {
			j.HWAccel = "software"
			j.Progress = 0
			j.OutTimeSec = 0
		})
		fallbackArgs := BuildConvertFFmpegArgs(srcRealPath, tempPath, "", false, copyAudio)
		err = m.runFFmpegOnce(ctx, id, fallbackArgs, cur.DurationSec)
	}

	if err != nil {
		final := m.updateJob(id, func(j *ConvertJob) {
			if ctx.Err() != nil {
				j.Status = ConvertCancelled
				j.Error = "사용자 취소"
			} else {
				j.Status = ConvertError
				j.Error = err.Error()
			}
		})
		if onComplete != nil {
			onComplete(final)
		}
		return
	}

	if renameErr := os.Rename(tempPath, dstRealPath); renameErr != nil {
		final := m.updateJob(id, func(j *ConvertJob) {
			j.Status = ConvertError
			j.Error = "변환 파일 저장 실패: " + renameErr.Error()
		})
		if onComplete != nil {
			onComplete(final)
		}
		return
	}

	if cur.ReplaceOriginal && srcRealPath != dstRealPath {
		_ = os.Remove(srcRealPath)
	}

	final := m.updateJob(id, func(j *ConvertJob) {
		j.Status = ConvertDone
		j.Progress = 100
	})
	if onComplete != nil {
		onComplete(final)
	}
}

func (h *Handler) handleStartConvert(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RootID          string `json:"rootId"`
			RelPath         string `json:"relPath"`
			ReplaceOriginal bool   `json:"replaceOriginal"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
			return
		}
		if h.permChecker != nil {
			canRead, canWrite := h.permChecker(r, req.RootID)
			if !canRead || !canWrite {
				httputil.WriteError(w, http.StatusForbidden, "이 공유 폴더에 쓰기 권한이 없습니다.")
				return
			}
		}
		if err := h.jail.CheckWritable(req.RootID, accessTier); err != nil {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		realPath, cleanRel, err := h.jail.ResolveExistingForTier(req.RootID, req.RelPath, accessTier)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		st, err := os.Stat(realPath)
		if err != nil || st.IsDir() {
			httputil.WriteError(w, http.StatusBadRequest, "유효한 영상 파일이 아닙니다.")
			return
		}

		probe := ProbeMedia(r.Context(), realPath)
		job, err := h.converter.Start(req.RootID, cleanRel, realPath, probe, req.ReplaceOriginal, nil)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if h.auditFn != nil {
			h.auditFn(r, "files", "영상 변환 시작", req.RootID+"/"+cleanRel, "-> "+job.DstFileName)
		}
		httputil.WriteJSON(w, http.StatusAccepted, map[string]any{"job": job})
	}
}

func (h *Handler) handleListConverts(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		all := h.converter.List()
		filtered := make([]ConvertJob, 0, len(all))
		for _, job := range all {
			if _, err := h.jail.RootForTier(job.RootID, accessTier); err != nil {
				continue
			}
			if h.permChecker != nil {
				canRead, _ := h.permChecker(r, job.RootID)
				if !canRead {
					continue
				}
			}
			filtered = append(filtered, job)
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"jobs": filtered,
		})
	}
}

func (h *Handler) handleCancelConvert(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(chi.URLParam(r, "id"))
		if id == "" {
			httputil.WriteError(w, http.StatusBadRequest, "유효한 작업 ID가 아닙니다.")
			return
		}
		job, ok := h.converter.Get(id)
		if !ok {
			httputil.WriteError(w, http.StatusNotFound, "진행 중인 변환 작업을 찾을 수 없습니다.")
			return
		}
		if h.permChecker != nil {
			canRead, canWrite := h.permChecker(r, job.RootID)
			if !canRead || !canWrite {
				httputil.WriteError(w, http.StatusForbidden, "이 공유 폴더의 변환 작업을 취소할 권한이 없습니다.")
				return
			}
		}
		if err := h.jail.CheckWritable(job.RootID, accessTier); err != nil {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		if !h.converter.Cancel(id) {
			httputil.WriteError(w, http.StatusNotFound, "진행 중인 변환 작업을 찾을 수 없습니다.")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}
