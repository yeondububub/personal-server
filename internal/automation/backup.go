package automation

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BackupJob struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	SrcRootID  string `json:"srcRootId"`
	SrcRelPath string `json:"srcRelPath"`
	DstRootID  string `json:"dstRootId"`
	DstRelPath string `json:"dstRelPath"`
	Mode       string `json:"mode"` // "archive" | "mirror"
	KeepCount  int    `json:"keepCount"`
	LastRunAt  int64  `json:"lastRunAt"`
	LastStatus string `json:"lastStatus"`
	LastError  string `json:"lastError"`
	CreatedAt  int64  `json:"createdAt"`
}

type BackupSnapshot struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	CreatedAt int64  `json:"createdAt"`
}

func sanitizePrefix(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteRune('_')
		}
	}
	res := strings.Trim(b.String(), "_-")
	if res == "" {
		return "backup"
	}
	if len(res) > 32 {
		res = res[:32]
	}
	return res
}

func (s *Service) ListBackups() ([]BackupJob, error) {
	rows, err := s.db.Query(
		`SELECT id, name, src_root_id, src_rel_path, dst_root_id, dst_rel_path, mode, keep_count, last_run_at, last_status, last_error, created_at
		 FROM backup_jobs ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]BackupJob, 0)
	for rows.Next() {
		var j BackupJob
		if err := rows.Scan(&j.ID, &j.Name, &j.SrcRootID, &j.SrcRelPath, &j.DstRootID, &j.DstRelPath, &j.Mode, &j.KeepCount, &j.LastRunAt, &j.LastStatus, &j.LastError, &j.CreatedAt); err != nil {
			continue
		}
		out = append(out, j)
	}
	return out, nil
}

func (s *Service) getBackup(id int64) (BackupJob, error) {
	var j BackupJob
	err := s.db.QueryRow(
		`SELECT id, name, src_root_id, src_rel_path, dst_root_id, dst_rel_path, mode, keep_count, last_run_at, last_status, last_error, created_at
		 FROM backup_jobs WHERE id = ?`,
		id,
	).Scan(&j.ID, &j.Name, &j.SrcRootID, &j.SrcRelPath, &j.DstRootID, &j.DstRelPath, &j.Mode, &j.KeepCount, &j.LastRunAt, &j.LastStatus, &j.LastError, &j.CreatedAt)
	return j, err
}

func (s *Service) RunBackup(ctx context.Context, id int64) (string, error) {
	job, err := s.getBackup(id)
	if err != nil {
		return "", errors.New("백업 작업을 찾을 수 없습니다")
	}

	srcReal, _, err := s.jail.ResolveExisting(job.SrcRootID, job.SrcRelPath)
	if err != nil {
		s.recordBackupResult(id, "error", err.Error())
		return "", err
	}
	if err := s.jail.EnsureDirForTier(job.DstRootID, job.DstRelPath, "private"); err != nil {
		s.recordBackupResult(id, "error", err.Error())
		return "", err
	}
	dstReal, _, err := s.jail.ResolveExisting(job.DstRootID, job.DstRelPath)
	if err != nil {
		s.recordBackupResult(id, "error", err.Error())
		return "", err
	}

	sep := string(os.PathSeparator)
	if dstReal == srcReal || strings.HasPrefix(dstReal, srcReal+sep) {
		err = errors.New("대상 경로가 원본 폴더 내부에 있어 백업할 수 없습니다")
		s.recordBackupResult(id, "error", err.Error())
		return "", err
	}

	var summary string
	if job.Mode == "mirror" {
		copied, mirrorErr := mirrorDir(ctx, srcReal, dstReal)
		if mirrorErr != nil {
			s.recordBackupResult(id, "error", mirrorErr.Error())
			return "", mirrorErr
		}
		summary = fmt.Sprintf("미러 동기화 완료 (%d개 파일 갱신)", copied)
	} else {
		prefix := fmt.Sprintf("bak%d_%s_", job.ID, sanitizePrefix(job.Name))
		archiveName := fmt.Sprintf("%s%s.tar.gz", prefix, time.Now().Format("20060102_150405"))
		archivePath := filepath.Join(dstReal, archiveName)
		count, tarErr := createTarGz(ctx, srcReal, archivePath)
		if tarErr != nil {
			_ = os.Remove(archivePath)
			s.recordBackupResult(id, "error", tarErr.Error())
			return "", tarErr
		}
		pruned := pruneOldArchives(dstReal, prefix, job.KeepCount)
		summary = fmt.Sprintf("스냅샷 생성 완료: %s (%d개 파일, 이전 %d개 정리)", archiveName, count, pruned)
	}

	s.recordBackupResult(id, "ok", "")
	return summary, nil
}

func (s *Service) recordBackupResult(id int64, status, errMsg string) {
	_, _ = s.db.Exec(
		`UPDATE backup_jobs SET last_run_at = ?, last_status = ?, last_error = ? WHERE id = ?`,
		time.Now().Unix(), status, errMsg, id,
	)
}

func createTarGz(ctx context.Context, srcDir, outPath string) (int, error) {
	tmpPath := outPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)

	fileCount := 0
	walkErr := filepath.WalkDir(srcDir, func(curr string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if curr == srcDir {
			return nil
		}
		name := d.Name()
		if name == "#recycle" || strings.HasPrefix(name, ".ps-atomic-") || strings.HasPrefix(name, ".ps-upload-") || strings.HasPrefix(name, ".ps-convert-") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		rel, relErr := filepath.Rel(srcDir, curr)
		if relErr != nil {
			return nil
		}
		hdr, hdrErr := tar.FileInfoHeader(info, "")
		if hdrErr != nil {
			return nil
		}
		hdr.Name = filepath.ToSlash(rel)
		if info.IsDir() {
			hdr.Name += "/"
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		in, openErr := os.Open(curr)
		if openErr != nil {
			return nil
		}
		_, copyErr := io.Copy(tw, in)
		_ = in.Close()
		if copyErr != nil {
			return copyErr
		}
		fileCount++
		return nil
	})

	closeTarErr := tw.Close()
	closeGzErr := gw.Close()
	closeFileErr := f.Close()
	if walkErr != nil {
		_ = os.Remove(tmpPath)
		return 0, walkErr
	}
	if closeTarErr != nil {
		_ = os.Remove(tmpPath)
		return 0, closeTarErr
	}
	if closeGzErr != nil {
		_ = os.Remove(tmpPath)
		return 0, closeGzErr
	}
	if closeFileErr != nil {
		_ = os.Remove(tmpPath)
		return 0, closeFileErr
	}
	if err := os.Rename(tmpPath, outPath); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	return fileCount, nil
}

func pruneOldArchives(dirPath, prefix string, keepCount int) int {
	if keepCount <= 0 {
		keepCount = 5
	}
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return 0
	}
	type item struct {
		name string
		ts   int64
	}
	var list []item
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".tar.gz") {
			if info, err := e.Info(); err == nil {
				list = append(list, item{name: e.Name(), ts: info.ModTime().UnixNano()})
			}
		}
	}
	if len(list) <= keepCount {
		return 0
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ts > list[j].ts })
	pruned := 0
	for _, old := range list[keepCount:] {
		if os.Remove(filepath.Join(dirPath, old.name)) == nil {
			pruned++
		}
	}
	return pruned
}

func mirrorDir(ctx context.Context, srcDir, dstDir string) (int, error) {
	copied := 0
	err := filepath.WalkDir(srcDir, func(curr string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if curr == srcDir {
			return nil
		}
		name := d.Name()
		if name == "#recycle" || strings.HasPrefix(name, ".ps-atomic-") || strings.HasPrefix(name, ".ps-upload-") || strings.HasPrefix(name, ".ps-convert-") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		rel, relErr := filepath.Rel(srcDir, curr)
		if relErr != nil {
			return nil
		}
		target := filepath.Join(dstDir, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if dstInfo, statErr := os.Stat(target); statErr == nil && !dstInfo.IsDir() {
			if dstInfo.Size() == info.Size() && dstInfo.ModTime().Unix() == info.ModTime().Unix() {
				return nil
			}
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := os.Open(curr)
		if err != nil {
			return nil
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			_ = in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		_ = in.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		_ = os.Chtimes(target, info.ModTime(), info.ModTime())
		copied++
		return nil
	})
	return copied, err
}

func (s *Service) ListSnapshots(jobID int64) ([]BackupSnapshot, error) {
	job, err := s.getBackup(jobID)
	if err != nil {
		return nil, errors.New("백업 작업을 찾을 수 없습니다")
	}
	dstReal, _, err := s.jail.ResolveExisting(job.DstRootID, job.DstRelPath)
	if err != nil {
		return []BackupSnapshot{}, nil
	}
	prefix := fmt.Sprintf("bak%d_", job.ID)
	entries, err := os.ReadDir(dstReal)
	if err != nil {
		return []BackupSnapshot{}, nil
	}
	snaps := make([]BackupSnapshot, 0)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".tar.gz") {
			if info, infoErr := e.Info(); infoErr == nil {
				snaps = append(snaps, BackupSnapshot{
					Name:      e.Name(),
					Size:      info.Size(),
					CreatedAt: info.ModTime().Unix(),
				})
			}
		}
	}
	sort.Slice(snaps, func(i, j int) bool { return snaps[i].CreatedAt > snaps[j].CreatedAt })
	return snaps, nil
}

func (s *Service) RestoreSnapshot(jobID int64, archiveName string) (int, error) {
	job, err := s.getBackup(jobID)
	if err != nil {
		return 0, errors.New("백업 작업을 찾을 수 없습니다")
	}
	cleanName := filepath.Base(strings.TrimSpace(archiveName))
	prefix := fmt.Sprintf("bak%d_", job.ID)
	if !strings.HasPrefix(cleanName, prefix) || !strings.HasSuffix(cleanName, ".tar.gz") {
		return 0, errors.New("유효하지 않은 스냅샷 파일명입니다")
	}
	dstReal, _, err := s.jail.ResolveExisting(job.DstRootID, job.DstRelPath)
	if err != nil {
		return 0, err
	}
	archivePath := filepath.Join(dstReal, cleanName)
	if err := s.jail.EnsureDirForTier(job.SrcRootID, job.SrcRelPath, "private"); err != nil {
		return 0, err
	}
	restoreDir, _, err := s.jail.ResolveExisting(job.SrcRootID, job.SrcRelPath)
	if err != nil {
		return 0, err
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return 0, err
	}
	defer func() { _ = gr.Close() }()

	tr := tar.NewReader(gr)
	sep := string(os.PathSeparator)
	restored := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return restored, err
		}
		cleanRel := filepath.Clean(strings.ReplaceAll(hdr.Name, "\\", "/"))
		if cleanRel == "." || cleanRel == "" || strings.HasPrefix(cleanRel, "/") || strings.HasPrefix(cleanRel, "..") {
			continue
		}
		outPath := filepath.Join(restoreDir, filepath.FromSlash(cleanRel))
		if outPath != restoreDir && !strings.HasPrefix(outPath, restoreDir+sep) {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			_ = os.MkdirAll(outPath, 0o755)
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				return restored, err
			}
			out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return restored, err
			}
			_, copyErr := io.Copy(out, io.LimitReader(tr, 4*1024*1024*1024))
			_ = out.Close()
			if copyErr != nil {
				return restored, copyErr
			}
			restored++
		}
	}
	return restored, nil
}
