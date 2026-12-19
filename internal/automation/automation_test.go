package automation

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"personal-server/internal/config"
	"personal-server/internal/db"
	"personal-server/internal/files"
)

func TestCronMatches(t *testing.T) {
	ts := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC) // Sunday 03:00
	if !CronMatches("0 3 * * 0", ts) {
		t.Fatal("expected Sunday 03:00 to match")
	}
	if !CronMatches("0 */3 * * *", ts) {
		t.Fatal("expected every 3h to match 03:00")
	}
	if CronMatches("30 3 * * *", ts) {
		t.Fatal("expected 03:30 not to match 03:00")
	}
	if norm, err := NormalizeSchedule("daily_03"); err != nil || norm != "0 3 * * *" {
		t.Fatalf("unexpected preset normalization: %q, %v", norm, err)
	}
}

func TestBackupArchiveAndRestore(t *testing.T) {
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srcDir := filepath.Join(tmp, "src")
	dstDir := filepath.Join(tmp, "dst")
	_ = os.MkdirAll(filepath.Join(srcDir, "sub"), 0o755)
	_ = os.MkdirAll(dstDir, 0o755)
	origFile := filepath.Join(srcDir, "sub", "hello.txt")
	if err := os.WriteFile(origFile, []byte("important data"), 0o644); err != nil {
		t.Fatal(err)
	}

	conn, err := db.Open(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	jail := files.NewJail([]config.MountRoot{
		{ID: "src", Name: "Source", Path: srcDir},
		{ID: "dst", Name: "Dest", Path: dstDir},
	})
	svc := NewService(conn, jail)

	res, err := conn.Exec(
		`INSERT INTO backup_jobs (name, src_root_id, src_rel_path, dst_root_id, dst_rel_path, mode, keep_count, created_at)
		 VALUES ('docs', 'src', '', 'dst', '', 'archive', 3, ?)`,
		time.Now().Unix(),
	)
	if err != nil {
		t.Fatal(err)
	}
	jobID, _ := res.LastInsertId()

	if _, err := svc.RunBackup(context.Background(), jobID); err != nil {
		t.Fatalf("RunBackup: %v", err)
	}

	snaps, err := svc.ListSnapshots(jobID)
	if err != nil || len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %d (%v)", len(snaps), err)
	}

	// Simulate accidental permanent deletion, then restore
	_ = os.Remove(origFile)
	restored, err := svc.RestoreSnapshot(jobID, snaps[0].Name)
	if err != nil || restored != 1 {
		t.Fatalf("RestoreSnapshot: restored=%d err=%v", restored, err)
	}
	got, err := os.ReadFile(origFile)
	if err != nil || string(got) != "important data" {
		t.Fatalf("restored file mismatch: %q (%v)", string(got), err)
	}
}
