package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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
	defaultDupMinSizeKB = 1
	defaultDupMaxGroups = 100
	maxDupMaxGroups     = 500
	maxDupWalkEntries   = 200000
	partialHashWindow   = 64 * 1024
)

type DuplicateFileEntry struct {
	Name      string `json:"name"`
	RelPath   string `json:"relPath"`
	ParentRel string `json:"parentRel"`
	Kind      string `json:"kind"`
	ModTime   int64  `json:"modTime"`
}

type DuplicateGroup struct {
	Hash        string               `json:"hash"`
	Size        int64                `json:"size"`
	Count       int                  `json:"count"`
	WastedBytes int64                `json:"wastedBytes"`
	Files       []DuplicateFileEntry `json:"files"`
}

type DuplicatesResponse struct {
	RootID           string           `json:"rootId"`
	RootName         string           `json:"rootName"`
	RelPath          string           `json:"relPath"`
	ReadOnly         bool             `json:"readOnly"`
	ScannedFiles     int64            `json:"scannedFiles"`
	ScannedMs        int64            `json:"scannedMs"`
	Truncated        bool             `json:"truncated"`
	TotalGroups      int              `json:"totalGroups"`
	DuplicateFiles   int              `json:"duplicateFiles"`
	ReclaimableBytes int64            `json:"reclaimableBytes"`
	Groups           []DuplicateGroup `json:"groups"`
}

type dupCandidate struct {
	realPath string
	size     int64
	entry    DuplicateFileEntry
}

func computePartialHash(ctx context.Context, path string, size int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	buf := make([]byte, partialHashWindow)

	n, readErr := io.ReadFull(f, buf)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return "", readErr
	}
	h.Write(buf[:n])

	if size > int64(partialHashWindow*2) {
		if _, seekErr := f.Seek(size-partialHashWindow, io.SeekStart); seekErr == nil {
			n2, readErr2 := io.ReadFull(f, buf)
			if readErr2 != nil && !errors.Is(readErr2, io.EOF) && !errors.Is(readErr2, io.ErrUnexpectedEOF) {
				return "", readErr2
			}
			h.Write(buf[:n2])
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func computeFullSHA256(ctx context.Context, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	buf := make([]byte, 256*1024)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, readErr := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (h *Handler) handleDuplicates(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		rootID := strings.TrimSpace(q.Get("root"))
		basePath := strings.TrimSpace(q.Get("path"))
		if !h.requireRead(w, r, rootID) {
			return
		}

		minBytes := int64(defaultDupMinSizeKB) * 1024
		if rawMin := strings.TrimSpace(q.Get("minSizeKB")); rawMin != "" {
			if parsed, err := strconv.ParseInt(rawMin, 10, 64); err == nil {
				if parsed < 0 {
					parsed = 0
				}
				minBytes = parsed * 1024
			}
		}

		maxGroups := defaultDupMaxGroups
		if rawMax := strings.TrimSpace(q.Get("maxGroups")); rawMax != "" {
			if parsed, err := strconv.Atoi(rawMax); err == nil {
				if parsed < 1 {
					parsed = 1
				}
				if parsed > maxDupMaxGroups {
					parsed = maxDupMaxGroups
				}
				maxGroups = parsed
			}
		}

		startReal, cleanBase, err := h.jail.ResolveExistingForTier(rootID, basePath, accessTier)
		if err != nil {
			writeJailError(w, err)
			return
		}
		st, err := os.Stat(startReal)
		if err != nil {
			httputil.WriteError(w, http.StatusNotFound, "대상을 찾을 수 없습니다.")
			return
		}
		if !st.IsDir() {
			httputil.WriteError(w, http.StatusBadRequest, "폴더 경로만 중복 검사를 수행할 수 있습니다.")
			return
		}

		rootCfg, _ := h.jail.Root(rootID)
		readOnly := rootCfg.ReadOnly
		if !readOnly && h.permChecker != nil {
			_, canWrite := h.permChecker(r, rootID)
			if !canWrite {
				readOnly = true
			}
		}

		searchingRecycle := isRecycleRel(cleanBase)
		startedAt := time.Now()
		ctx := r.Context()

		// Stage 1: Group regular files by exact byte size.
		bySize := make(map[int64][]dupCandidate)
		var scannedFiles int64
		var visited int
		truncated := false
		errStop := errors.New("stop")

		walkErr := filepath.WalkDir(startReal, func(current string, d fs.DirEntry, wErr error) error {
			if wErr != nil {
				return nil
			}
			if current == startReal {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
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

			visited++
			if visited > maxDupWalkEntries {
				truncated = true
				return errStop
			}

			if d.IsDir() || d.Type()&os.ModeSymlink != 0 {
				return nil
			}

			info, infoErr := d.Info()
			if infoErr != nil {
				return nil
			}
			scannedFiles++
			size := info.Size()
			if size < minBytes {
				return nil
			}

			relFromStart, relErr := filepath.Rel(startReal, current)
			if relErr != nil {
				return nil
			}
			fullRel := joinUsageRel(cleanBase, filepath.ToSlash(relFromStart))
			parentRel := ""
			if idx := strings.LastIndex(fullRel, "/"); idx > 0 {
				parentRel = fullRel[:idx]
			}

			bySize[size] = append(bySize[size], dupCandidate{
				realPath: current,
				size:     size,
				entry: DuplicateFileEntry{
					Name:      name,
					RelPath:   fullRel,
					ParentRel: parentRel,
					Kind:      ClassifyFile(name, false),
					ModTime:   info.ModTime().Unix(),
				},
			})
			return nil
		})

		if walkErr != nil && !errors.Is(walkErr, errStop) && ctx.Err() != nil {
			return
		}

		// Stage 2 & 3: Partial hash filter -> full SHA-256 verification.
		groups := make([]DuplicateGroup, 0)
		for size, candidates := range bySize {
			if len(candidates) < 2 {
				continue
			}
			if ctx.Err() != nil {
				return
			}

			byPartial := make(map[string][]dupCandidate)
			for _, cand := range candidates {
				ph, hashErr := computePartialHash(ctx, cand.realPath, size)
				if hashErr != nil {
					if ctx.Err() != nil {
						return
					}
					continue
				}
				byPartial[ph] = append(byPartial[ph], cand)
			}

			for _, partialBucket := range byPartial {
				if len(partialBucket) < 2 {
					continue
				}
				byFull := make(map[string][]DuplicateFileEntry)
				for _, cand := range partialBucket {
					fh, hashErr := computeFullSHA256(ctx, cand.realPath)
					if hashErr != nil {
						if ctx.Err() != nil {
							return
						}
						continue
					}
					byFull[fh] = append(byFull[fh], cand.entry)
				}

				for fullHash, matched := range byFull {
					if len(matched) < 2 {
						continue
					}
					sort.Slice(matched, func(i, j int) bool {
						if matched[i].ModTime != matched[j].ModTime {
							return matched[i].ModTime < matched[j].ModTime
						}
						if len(matched[i].RelPath) != len(matched[j].RelPath) {
							return len(matched[i].RelPath) < len(matched[j].RelPath)
						}
						return matched[i].RelPath < matched[j].RelPath
					})
					groups = append(groups, DuplicateGroup{
						Hash:        fullHash,
						Size:        size,
						Count:       len(matched),
						WastedBytes: size * int64(len(matched)-1),
						Files:       matched,
					})
				}
			}
		}

		sort.Slice(groups, func(i, j int) bool {
			if groups[i].WastedBytes != groups[j].WastedBytes {
				return groups[i].WastedBytes > groups[j].WastedBytes
			}
			if groups[i].Size != groups[j].Size {
				return groups[i].Size > groups[j].Size
			}
			return groups[i].Hash < groups[j].Hash
		})

		totalGroups := len(groups)
		var totalDupFiles int
		var totalReclaimable int64
		for _, g := range groups {
			totalDupFiles += g.Count - 1
			totalReclaimable += g.WastedBytes
		}

		if len(groups) > maxGroups {
			groups = groups[:maxGroups]
			truncated = true
		}

		httputil.WriteJSON(w, http.StatusOK, DuplicatesResponse{
			RootID:           rootID,
			RootName:         rootCfg.Name,
			RelPath:          cleanBase,
			ReadOnly:         readOnly,
			ScannedFiles:     scannedFiles,
			ScannedMs:        time.Since(startedAt).Milliseconds(),
			Truncated:        truncated,
			TotalGroups:      totalGroups,
			DuplicateFiles:   totalDupFiles,
			ReclaimableBytes: totalReclaimable,
			Groups:           groups,
		})
	}
}
