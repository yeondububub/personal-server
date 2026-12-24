package files

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"personal-server/internal/httputil"
)

const (
	recycleDirName  = "#recycle"
	recycleMetaName = ".meta"
	maxSearchHits   = 300
	maxExtractFiles = 5000
	maxExtractBytes = 2 * 1024 * 1024 * 1024 // 2 GB
)

type recycleMeta struct {
	OriginalRel string `json:"originalRel"`
	Name        string `json:"name"`
	DeletedAt   int64  `json:"deletedAt"`
	IsDir       bool   `json:"isDir"`
}

func isRecycleRel(cleanRel string) bool {
	return cleanRel == recycleDirName || strings.HasPrefix(cleanRel, recycleDirName+"/")
}

func (h *Handler) moveToRecycle(rootPath, targetReal, cleanRel string, st os.FileInfo) (string, error) {
	recycleRoot := filepath.Join(rootPath, recycleDirName)
	metaDir := filepath.Join(recycleRoot, recycleMetaName)
	if err := os.MkdirAll(metaDir, 0o755); err != nil {
		return "", err
	}

	baseName := filepath.Base(cleanRel)
	destName := pickUniqueName(recycleRoot, baseName, "")
	destPath := filepath.Join(recycleRoot, destName)

	if err := moveEntryCrossDeviceSafe(targetReal, destPath, st); err != nil {
		return "", err
	}

	meta := recycleMeta{
		OriginalRel: cleanRel,
		Name:        baseName,
		DeletedAt:   time.Now().Unix(),
		IsDir:       st.IsDir(),
	}
	if raw, err := json.Marshal(meta); err == nil {
		_ = os.WriteFile(filepath.Join(metaDir, destName+".json"), raw, 0o600)
	}
	return recycleDirName + "/" + destName, nil
}

func pickUniqueName(dirPath, origName, tag string) string {
	candidate := origName
	if tag != "" {
		ext := filepath.Ext(origName)
		stem := strings.TrimSuffix(origName, ext)
		if stem == "" {
			stem = origName
			ext = ""
		}
		candidate = fmt.Sprintf("%s (%s)%s", stem, tag, ext)
	}
	if _, err := os.Lstat(filepath.Join(dirPath, candidate)); errors.Is(err, os.ErrNotExist) {
		return candidate
	}
	ext := filepath.Ext(origName)
	stem := strings.TrimSuffix(origName, ext)
	if stem == "" {
		stem = origName
		ext = ""
	}
	for i := 2; i <= 999; i++ {
		var name string
		if tag != "" {
			name = fmt.Sprintf("%s (%s %d)%s", stem, tag, i, ext)
		} else {
			name = fmt.Sprintf("%s (%d)%s", stem, i, ext)
		}
		if _, err := os.Lstat(filepath.Join(dirPath, name)); errors.Is(err, os.ErrNotExist) {
			return name
		}
	}
	return fmt.Sprintf("%s_%d%s", stem, time.Now().UnixNano(), ext)
}

func (h *Handler) handleSearch(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		rootID := q.Get("root")
		basePath := q.Get("path")
		if !h.requireRead(w, r, rootID) {
			return
		}
		keyword := strings.ToLower(strings.TrimSpace(q.Get("q")))
		kindFilter := strings.ToLower(strings.TrimSpace(q.Get("kind")))
		recursive := q.Get("recursive") != "false"

		var minBytes, maxBytes int64
		if raw := strings.TrimSpace(q.Get("minSizeMB")); raw != "" {
			if v, err := strconv.ParseFloat(raw, 64); err == nil && v > 0 {
				minBytes = int64(v * 1024 * 1024)
			}
		}
		if raw := strings.TrimSpace(q.Get("maxSizeMB")); raw != "" {
			if v, err := strconv.ParseFloat(raw, 64); err == nil && v > 0 {
				maxBytes = int64(v * 1024 * 1024)
			}
		}

		var fromUnix, toUnix int64
		if raw := strings.TrimSpace(q.Get("fromDate")); raw != "" {
			if t, err := time.ParseInLocation("2006-01-02", raw, time.Local); err == nil {
				fromUnix = t.Unix()
			}
		}
		if raw := strings.TrimSpace(q.Get("toDate")); raw != "" {
			if t, err := time.ParseInLocation("2006-01-02", raw, time.Local); err == nil {
				toUnix = t.Add(24*time.Hour - time.Second).Unix()
			}
		}

		startReal, cleanBase, err := h.jail.ResolveExistingForTier(rootID, basePath, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		searchingRecycle := isRecycleRel(cleanBase)

		hits := make([]Entry, 0)
		truncated := false
		errStop := errors.New("stop")

		_ = filepath.WalkDir(startReal, func(current string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if current == startReal {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".ps-atomic-") || strings.HasPrefix(name, ".ps-upload-") || name == recycleMetaName {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !searchingRecycle && name == recycleDirName && d.IsDir() {
				return filepath.SkipDir
			}

			relFromStart, relErr := filepath.Rel(startReal, current)
			if relErr != nil {
				return nil
			}
			cleanRel := filepath.ToSlash(relFromStart)
			if cleanBase != "" {
				cleanRel = cleanBase + "/" + cleanRel
			}

			info, statErr := d.Info()
			if statErr != nil {
				return nil
			}

			kind := ClassifyFile(name, info.IsDir())
			matched := true

			if keyword != "" && !strings.Contains(strings.ToLower(name), keyword) {
				matched = false
			}
			if matched && kindFilter != "" && kindFilter != "all" && kind != kindFilter {
				matched = false
			}
			if matched && minBytes > 0 && (info.IsDir() || info.Size() < minBytes) {
				matched = false
			}
			if matched && maxBytes > 0 && (info.IsDir() || info.Size() > maxBytes) {
				matched = false
			}
			if matched && fromUnix > 0 && info.ModTime().Unix() < fromUnix {
				matched = false
			}
			if matched && toUnix > 0 && info.ModTime().Unix() > toUnix {
				matched = false
			}

			if matched {
				hits = append(hits, Entry{
					Name:    name,
					RelPath: cleanRel,
					IsDir:   info.IsDir(),
					Size:    info.Size(),
					ModTime: info.ModTime().Unix(),
					Kind:    kind,
				})
				if len(hits) >= maxSearchHits {
					truncated = true
					return errStop
				}
			}

			if !recursive && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		})

		sort.Slice(hits, func(i, j int) bool {
			if hits[i].IsDir != hits[j].IsDir {
				return hits[i].IsDir
			}
			return strings.ToLower(hits[i].Name) < strings.ToLower(hits[j].Name)
		})

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"rootId":    rootID,
			"basePath":  cleanBase,
			"entries":   hits,
			"truncated": truncated,
		})
	}
}

func (h *Handler) handleCopy(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			FromRootID string `json:"fromRootId"`
			FromRel    string `json:"fromRel"`
			ToRootID   string `json:"toRootId"`
			ToDirRel   string `json:"toDirRel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
			return
		}
		if strings.TrimSpace(req.FromRel) == "" {
			httputil.WriteError(w, http.StatusBadRequest, "루트 디렉토리는 복사할 수 없습니다.")
			return
		}
		if !h.requireRead(w, r, req.FromRootID) || !h.requireWrite(w, r, req.ToRootID) {
			return
		}
		if err := h.jail.CheckWritable(req.ToRootID, accessTier); err != nil {
			writeJailError(w, err)
			return
		}

		srcReal, srcCleanRel, err := h.jail.ResolveExistingForTier(req.FromRootID, req.FromRel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		srcInfo, err := os.Stat(srcReal)
		if err != nil {
			writeJailError(w, err)
			return
		}

		dstDirReal, dstDirCleanRel, err := h.jail.ResolveExistingForTier(req.ToRootID, req.ToDirRel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		dstDirInfo, err := os.Stat(dstDirReal)
		if err != nil || !dstDirInfo.IsDir() {
			httputil.WriteError(w, http.StatusBadRequest, "복사 대상 경로가 폴더가 아닙니다.")
			return
		}

		leafName := filepath.Base(srcCleanRel)
		finalName := leafName
		if _, err := os.Lstat(filepath.Join(dstDirReal, finalName)); err == nil {
			finalName = pickUniqueName(dstDirReal, leafName, "복사본")
		}
		targetRel := finalName
		if dstDirCleanRel != "" {
			targetRel = dstDirCleanRel + "/" + finalName
		}

		dstReal, cleanTo, err := h.jail.ResolveCreateTargetForTier(req.ToRootID, targetRel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		if srcInfo.IsDir() && (dstReal == srcReal || strings.HasPrefix(dstReal, srcReal+string(os.PathSeparator))) {
			httputil.WriteError(w, http.StatusBadRequest, "폴더를 자기 자신의 하위 폴더로 복사할 수 없습니다.")
			return
		}

		if srcInfo.IsDir() {
			if err := copyDirRecursive(srcReal, dstReal); err != nil {
				_ = os.RemoveAll(dstReal)
				httputil.WriteError(w, http.StatusInternalServerError, "폴더 복사에 실패했습니다.")
				return
			}
		} else {
			if err := copyFileToPath(srcReal, dstReal, srcInfo.Mode()); err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "파일 복사에 실패했습니다.")
				return
			}
		}

		h.logAudit(r, "files", "파일 복사", req.ToRootID+"/"+cleanTo, "원본: "+req.FromRootID+"/"+srcCleanRel)
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"rootId":  req.ToRootID,
			"relPath": cleanTo,
		})
	}
}

func copyFileToPath(srcPath, dstPath string, mode os.FileMode) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dstPath)
		return err
	}
	return out.Close()
}

func (h *Handler) handleExtract(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RootID   string `json:"rootId"`
			RelPath  string `json:"relPath"`
			ToDirRel string `json:"toDirRel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
			return
		}
		if !h.requireWrite(w, r, req.RootID) {
			return
		}
		if err := h.jail.CheckWritable(req.RootID, accessTier); err != nil {
			writeJailError(w, err)
			return
		}
		zipReal, cleanZipRel, err := h.jail.ResolveExistingForTier(req.RootID, req.RelPath, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		if !strings.EqualFold(filepath.Ext(zipReal), ".zip") {
			httputil.WriteError(w, http.StatusBadRequest, "현재 ZIP 파일(.zip)만 압축 해제를 지원합니다.")
			return
		}

		parentRel := ""
		if idx := strings.LastIndex(cleanZipRel, "/"); idx >= 0 {
			parentRel = cleanZipRel[:idx]
		}
		if strings.TrimSpace(req.ToDirRel) != "" {
			parentRel = req.ToDirRel
		}
		parentReal, cleanParentRel, err := h.jail.ResolveExistingForTier(req.RootID, parentRel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}

		stem := strings.TrimSuffix(filepath.Base(cleanZipRel), filepath.Ext(cleanZipRel))
		if stem == "" {
			stem = "extracted"
		}
		folderName := pickUniqueName(parentReal, stem, "")
		destRel := folderName
		if cleanParentRel != "" {
			destRel = cleanParentRel + "/" + folderName
		}
		destReal, cleanDestRel, err := h.jail.ResolveCreateTargetForTier(req.RootID, destRel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		if err := os.MkdirAll(destReal, 0o755); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "압축 해제 대상 폴더 생성에 실패했습니다.")
			return
		}

		zr, err := zip.OpenReader(zipReal)
		if err != nil {
			_ = os.RemoveAll(destReal)
			httputil.WriteError(w, http.StatusBadRequest, "유효한 ZIP 파일이 아닙니다.")
			return
		}
		defer func() { _ = zr.Close() }()

		if len(zr.File) > maxExtractFiles {
			_ = os.RemoveAll(destReal)
			httputil.WriteError(w, http.StatusBadRequest, fmt.Sprintf("압축 파일 내 항목이 너무 많습니다 (최대 %d개).", maxExtractFiles))
			return
		}

		var totalWritten int64
		extractedCount := 0
		for _, f := range zr.File {
			cleanEntry := filepath.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
			if cleanEntry == "." || cleanEntry == "" || strings.HasPrefix(cleanEntry, "/") || strings.HasPrefix(cleanEntry, "..") {
				continue
			}
			outPath := filepath.Join(destReal, cleanEntry)
			if !strings.HasPrefix(outPath, destReal+string(os.PathSeparator)) && outPath != destReal {
				continue
			}
			if f.FileInfo().IsDir() {
				_ = os.MkdirAll(outPath, 0o755)
				continue
			}
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				_ = os.RemoveAll(destReal)
				httputil.WriteError(w, http.StatusInternalServerError, "압축 해제 중 폴더 생성 실패")
				return
			}
			rc, err := f.Open()
			if err != nil {
				_ = os.RemoveAll(destReal)
				httputil.WriteError(w, http.StatusInternalServerError, "압축 파일 항목을 읽지 못했습니다.")
				return
			}
			outFile, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				_ = rc.Close()
				_ = os.RemoveAll(destReal)
				httputil.WriteError(w, http.StatusInternalServerError, "압축 해제 파일 쓰기 실패")
				return
			}
			limited := io.LimitReader(rc, maxExtractBytes-totalWritten+1)
			n, copyErr := io.Copy(outFile, limited)
			_ = outFile.Close()
			_ = rc.Close()
			totalWritten += n
			if copyErr != nil || totalWritten > maxExtractBytes {
				_ = os.RemoveAll(destReal)
				httputil.WriteError(w, http.StatusBadRequest, "압축 해제 용량 제한(2GB)을 초과했습니다.")
				return
			}
			extractedCount++
		}

		h.logAudit(r, "files", "ZIP 압축 해제", req.RootID+"/"+cleanDestRel, fmt.Sprintf("%d개 파일 해제", extractedCount))
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"rootId":         req.RootID,
			"relPath":        cleanDestRel,
			"extractedCount": extractedCount,
		})
	}
}

func (h *Handler) handleStat(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rootID := r.URL.Query().Get("root")
		rel := r.URL.Query().Get("path")
		if !h.requireRead(w, r, rootID) {
			return
		}

		targetReal, cleanRel, err := h.jail.ResolveExistingForTier(rootID, rel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		st, err := os.Stat(targetReal)
		if err != nil {
			writeJailError(w, err)
			return
		}
		rootCfg, _ := h.jail.Root(rootID)

		totalBytes := st.Size()
		fileCount := 0
		dirCount := 0
		if st.IsDir() {
			totalBytes = 0
			visited := 0
			_ = filepath.WalkDir(targetReal, func(current string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil || current == targetReal {
					return nil
				}
				visited++
				if visited > 20000 {
					return filepath.SkipAll
				}
				if d.IsDir() {
					dirCount++
					return nil
				}
				fileCount++
				if info, iErr := d.Info(); iErr == nil {
					totalBytes += info.Size()
				}
				return nil
			})
		}

		name := filepath.Base(cleanRel)
		if cleanRel == "" {
			name = rootCfg.Name
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"rootId":     rootID,
			"rootName":   rootCfg.Name,
			"relPath":    cleanRel,
			"name":       name,
			"isDir":      st.IsDir(),
			"kind":       ClassifyFile(name, st.IsDir()),
			"sizeBytes":  st.Size(),
			"totalBytes": totalBytes,
			"fileCount":  fileCount,
			"dirCount":   dirCount,
			"modTime":    st.ModTime().Unix(),
			"mode":       st.Mode().String(),
			"readOnly":   rootCfg.ReadOnly,
		})
	}
}

func (h *Handler) handleRecycleRestore(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RootID  string `json:"rootId"`
			RelPath string `json:"relPath"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
			return
		}
		if !h.requireWrite(w, r, req.RootID) {
			return
		}
		if err := h.jail.CheckWritable(req.RootID, accessTier); err != nil {
			writeJailError(w, err)
			return
		}
		srcReal, cleanRel, err := h.jail.ResolveExistingForTier(req.RootID, req.RelPath, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		if !isRecycleRel(cleanRel) || cleanRel == recycleDirName {
			httputil.WriteError(w, http.StatusBadRequest, "휴지통 내부 항목만 복원할 수 있습니다.")
			return
		}
		st, err := os.Lstat(srcReal)
		if err != nil {
			writeJailError(w, err)
			return
		}

		rootCfg, _ := h.jail.Root(req.RootID)
		entryName := filepath.Base(cleanRel)
		metaPath := filepath.Join(rootCfg.Path, recycleDirName, recycleMetaName, entryName+".json")

		targetRel := entryName
		if raw, err := os.ReadFile(metaPath); err == nil {
			var meta recycleMeta
			if json.Unmarshal(raw, &meta) == nil && strings.TrimSpace(meta.OriginalRel) != "" {
				targetRel = meta.OriginalRel
			}
		}

		parentRel := ""
		leafName := targetRel
		if idx := strings.LastIndex(targetRel, "/"); idx >= 0 {
			parentRel = targetRel[:idx]
			leafName = targetRel[idx+1:]
		}

		parentReal := rootCfg.Path
		if parentRel != "" {
			if pReal, _, pErr := h.jail.ResolveCreateTargetForTier(req.RootID, parentRel, accessTier); pErr == nil {
				_ = os.MkdirAll(pReal, 0o755)
				parentReal = pReal
			}
		}

		finalName := leafName
		if _, err := os.Lstat(filepath.Join(parentReal, finalName)); err == nil {
			finalName = pickUniqueName(parentReal, leafName, "복원")
		}
		finalRel := finalName
		if parentRel != "" {
			finalRel = parentRel + "/" + finalName
		}

		dstReal, cleanDstRel, err := h.jail.ResolveCreateTargetForTier(req.RootID, finalRel, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		if err := moveEntryCrossDeviceSafe(srcReal, dstReal, st); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "복원에 실패했습니다.")
			return
		}
		_ = os.Remove(metaPath)

		h.logAudit(r, "files", "휴지통 복원", req.RootID+"/"+cleanDstRel, "휴지통에서 복원")
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"relPath": cleanDstRel,
		})
	}
}

func (h *Handler) handleRecycleEmpty(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RootID string `json:"rootId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
			return
		}
		if !h.requireWrite(w, r, req.RootID) {
			return
		}
		if err := h.jail.CheckWritable(req.RootID, accessTier); err != nil {
			writeJailError(w, err)
			return
		}
		rootCfg, ok := h.jail.Root(req.RootID)
		if !ok {
			writeJailError(w, ErrUnknownRoot)
			return
		}
		recycleRoot := filepath.Join(rootCfg.Path, recycleDirName)
		if err := os.RemoveAll(recycleRoot); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "휴지통 비우기에 실패했습니다.")
			return
		}
		h.logAudit(r, "files", "휴지통 비우기", req.RootID+"/#recycle", "영구 삭제")
		httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}
