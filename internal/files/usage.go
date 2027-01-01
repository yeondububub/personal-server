package files

import (
	"container/heap"
	"errors"
	"io/fs"
	"math"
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
	defaultUsageTopN    = 20
	maxUsageTopN        = 100
	maxUsageWalkEntries = 200000
)

type UsageChild struct {
	Name      string  `json:"name"`
	RelPath   string  `json:"relPath"`
	IsDir     bool    `json:"isDir"`
	Kind      string  `json:"kind"`
	Bytes     int64   `json:"bytes"`
	FileCount int64   `json:"fileCount"`
	DirCount  int64   `json:"dirCount"`
	Percent   float64 `json:"percent"`
}

type UsageLargeFile struct {
	Name      string `json:"name"`
	RelPath   string `json:"relPath"`
	ParentRel string `json:"parentRel"`
	Kind      string `json:"kind"`
	Bytes     int64  `json:"bytes"`
	ModTime   int64  `json:"modTime"`
}

type UsageKindStat struct {
	Kind    string  `json:"kind"`
	Bytes   int64   `json:"bytes"`
	Count   int64   `json:"count"`
	Percent float64 `json:"percent"`
}

type UsageResponse struct {
	RootID       string           `json:"rootId"`
	RootName     string           `json:"rootName"`
	RelPath      string           `json:"relPath"`
	TotalBytes   int64            `json:"totalBytes"`
	FileCount    int64            `json:"fileCount"`
	DirCount     int64            `json:"dirCount"`
	ScannedMs    int64            `json:"scannedMs"`
	Truncated    bool             `json:"truncated"`
	Children     []UsageChild     `json:"children"`
	LargestFiles []UsageLargeFile `json:"largestFiles"`
	ByKind       []UsageKindStat  `json:"byKind"`
}

type largeFileMinHeap []UsageLargeFile

func (h largeFileMinHeap) Len() int { return len(h) }
func (h largeFileMinHeap) Less(i, j int) bool {
	if h[i].Bytes != h[j].Bytes {
		return h[i].Bytes < h[j].Bytes
	}
	return h[i].RelPath > h[j].RelPath
}
func (h largeFileMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *largeFileMinHeap) Push(x any)   { *h = append(*h, x.(UsageLargeFile)) }
func (h *largeFileMinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func roundPercent(part, total int64) float64 {
	if total <= 0 || part <= 0 {
		return 0
	}
	return math.Round((float64(part)/float64(total))*1000) / 10
}

func joinUsageRel(base, rel string) string {
	if base == "" {
		return rel
	}
	if rel == "" {
		return base
	}
	return base + "/" + rel
}

func (h *Handler) handleUsage(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		rootID := strings.TrimSpace(q.Get("root"))
		basePath := strings.TrimSpace(q.Get("path"))
		if !h.requireRead(w, r, rootID) {
			return
		}

		topN := defaultUsageTopN
		if rawTop := strings.TrimSpace(q.Get("top")); rawTop != "" {
			if parsed, err := strconv.Atoi(rawTop); err == nil {
				if parsed < 1 {
					parsed = 1
				}
				if parsed > maxUsageTopN {
					parsed = maxUsageTopN
				}
				topN = parsed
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
			httputil.WriteError(w, http.StatusBadRequest, "폴더 경로만 용량 분석을 수행할 수 있습니다.")
			return
		}

		rootCfg, _ := h.jail.Root(rootID)
		startedAt := time.Now()
		ctx := r.Context()

		childrenMap := make(map[string]*UsageChild)
		kindMap := make(map[string]*UsageKindStat)
		topHeap := &largeFileMinHeap{}
		heap.Init(topHeap)

		var totalBytes int64
		var totalFiles int64
		var totalDirs int64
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

			visited++
			if visited > maxUsageWalkEntries {
				truncated = true
				return errStop
			}

			relFromStart, relErr := filepath.Rel(startReal, current)
			if relErr != nil {
				return nil
			}
			relSlash := filepath.ToSlash(relFromStart)
			parts := strings.SplitN(relSlash, "/", 2)
			topName := parts[0]
			isDirectChild := len(parts) == 1

			child, ok := childrenMap[topName]
			if !ok {
				childIsDir := d.IsDir() || !isDirectChild
				child = &UsageChild{
					Name:    topName,
					RelPath: joinUsageRel(cleanBase, topName),
					IsDir:   childIsDir,
					Kind:    ClassifyFile(topName, childIsDir),
				}
				childrenMap[topName] = child
			}

			if d.IsDir() {
				totalDirs++
				if !isDirectChild {
					child.DirCount++
				}
				return nil
			}

			// Skip symlinks to avoid double-counting or escaping mount boundaries.
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}

			info, infoErr := d.Info()
			if infoErr != nil {
				return nil
			}
			size := info.Size()
			kind := ClassifyFile(name, false)

			totalBytes += size
			totalFiles++
			child.Bytes += size
			child.FileCount++

			ks, ok := kindMap[kind]
			if !ok {
				ks = &UsageKindStat{Kind: kind}
				kindMap[kind] = ks
			}
			ks.Bytes += size
			ks.Count++

			fullRel := joinUsageRel(cleanBase, relSlash)
			parentRel := ""
			if idx := strings.LastIndex(fullRel, "/"); idx > 0 {
				parentRel = fullRel[:idx]
			}

			candidate := UsageLargeFile{
				Name:      name,
				RelPath:   fullRel,
				ParentRel: parentRel,
				Kind:      kind,
				Bytes:     size,
				ModTime:   info.ModTime().Unix(),
			}
			if topHeap.Len() < topN {
				heap.Push(topHeap, candidate)
			} else if size > (*topHeap)[0].Bytes {
				(*topHeap)[0] = candidate
				heap.Fix(topHeap, 0)
			}

			return nil
		})

		if walkErr != nil && !errors.Is(walkErr, errStop) {
			if ctx.Err() != nil {
				return
			}
		}

		children := make([]UsageChild, 0, len(childrenMap))
		for _, c := range childrenMap {
			c.Percent = roundPercent(c.Bytes, totalBytes)
			children = append(children, *c)
		}
		sort.Slice(children, func(i, j int) bool {
			if children[i].Bytes != children[j].Bytes {
				return children[i].Bytes > children[j].Bytes
			}
			if children[i].IsDir != children[j].IsDir {
				return children[i].IsDir
			}
			return strings.ToLower(children[i].Name) < strings.ToLower(children[j].Name)
		})

		largest := make([]UsageLargeFile, topHeap.Len())
		for i := len(largest) - 1; i >= 0; i-- {
			largest[i] = heap.Pop(topHeap).(UsageLargeFile)
		}

		byKind := make([]UsageKindStat, 0, len(kindMap))
		for _, ks := range kindMap {
			ks.Percent = roundPercent(ks.Bytes, totalBytes)
			byKind = append(byKind, *ks)
		}
		sort.Slice(byKind, func(i, j int) bool {
			if byKind[i].Bytes != byKind[j].Bytes {
				return byKind[i].Bytes > byKind[j].Bytes
			}
			return byKind[i].Kind < byKind[j].Kind
		})

		httputil.WriteJSON(w, http.StatusOK, UsageResponse{
			RootID:       rootID,
			RootName:     rootCfg.Name,
			RelPath:      cleanBase,
			TotalBytes:   totalBytes,
			FileCount:    totalFiles,
			DirCount:     totalDirs,
			ScannedMs:    time.Since(startedAt).Milliseconds(),
			Truncated:    truncated,
			Children:     children,
			LargestFiles: largest,
			ByKind:       byKind,
		})
	}
}
