package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	if err := migrate(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT 'admin',
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS user_mount_permissions (
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	root_id TEXT NOT NULL,
	permission TEXT NOT NULL DEFAULT 'none',
	PRIMARY KEY (user_id, root_id)
);

CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS share_links (
	token TEXT PRIMARY KEY,
	root_id TEXT NOT NULL,
	rel_path TEXT NOT NULL,
	is_dir INTEGER NOT NULL DEFAULT 0,
	password_hash TEXT NOT NULL DEFAULT '',
	allow_download INTEGER NOT NULL DEFAULT 1,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_share_links_expires ON share_links(expires_at);

CREATE TABLE IF NOT EXISTS media_progress (
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	root_id TEXT NOT NULL,
	rel_path TEXT NOT NULL,
	position_sec REAL NOT NULL DEFAULT 0,
	duration_sec REAL NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (user_id, root_id, rel_path)
);

CREATE TABLE IF NOT EXISTS mount_roots (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	host_path TEXT NOT NULL,
	read_only INTEGER NOT NULL DEFAULT 0,
	private_only INTEGER NOT NULL DEFAULT 0,
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS wargame_instances (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	mode TEXT NOT NULL,
	template_kind TEXT NOT NULL DEFAULT '',
	entrypoint_file TEXT NOT NULL DEFAULT '',
	compose_file TEXT NOT NULL DEFAULT '',
	relax_security INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL,
	work_dir TEXT NOT NULL,
	image_tag TEXT NOT NULL DEFAULT '',
	container_id TEXT NOT NULL DEFAULT '',
	ports_json TEXT NOT NULL DEFAULT '[]',
	warnings_json TEXT NOT NULL DEFAULT '[]',
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL,
	last_error TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_wargame_expires ON wargame_instances(expires_at);

CREATE TABLE IF NOT EXISTS app_settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS login_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL,
	user_id INTEGER,
	ip_address TEXT NOT NULL DEFAULT '',
	user_agent TEXT NOT NULL DEFAULT '',
	access_tier TEXT NOT NULL DEFAULT 'public',
	success INTEGER NOT NULL DEFAULT 0,
	reason TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_login_history_created ON login_history(created_at DESC);

CREATE TABLE IF NOT EXISTS notifications (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	dedupe_key TEXT NOT NULL DEFAULT '',
	level TEXT NOT NULL DEFAULT 'info',
	category TEXT NOT NULL DEFAULT 'system',
	title TEXT NOT NULL,
	message TEXT NOT NULL DEFAULT '',
	read INTEGER NOT NULL DEFAULT 0,
	dismissed INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notifications_created ON notifications(created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_notifications_dedupe ON notifications(dedupe_key) WHERE dedupe_key != '';

CREATE TABLE IF NOT EXISTS audit_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	level TEXT NOT NULL DEFAULT 'info',
	category TEXT NOT NULL DEFAULT 'system',
	actor TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL,
	target TEXT NOT NULL DEFAULT '',
	detail TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs(created_at DESC);

CREATE TABLE IF NOT EXISTS file_requests (
	token TEXT PRIMARY KEY,
	root_id TEXT NOT NULL,
	rel_path TEXT NOT NULL,
	title TEXT NOT NULL,
	password_hash TEXT NOT NULL DEFAULT '',
	max_bytes INTEGER NOT NULL DEFAULT 0,
	expires_at INTEGER NOT NULL,
	upload_count INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_file_requests_expires ON file_requests(expires_at);

CREATE TABLE IF NOT EXISTS scheduled_tasks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	kind TEXT NOT NULL,
	schedule TEXT NOT NULL,
	config_json TEXT NOT NULL DEFAULT '{}',
	enabled INTEGER NOT NULL DEFAULT 1,
	last_run_at INTEGER NOT NULL DEFAULT 0,
	last_status TEXT NOT NULL DEFAULT '',
	last_output TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS backup_jobs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	src_root_id TEXT NOT NULL,
	src_rel_path TEXT NOT NULL DEFAULT '',
	dst_root_id TEXT NOT NULL,
	dst_rel_path TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT 'archive',
	keep_count INTEGER NOT NULL DEFAULT 5,
	last_run_at INTEGER NOT NULL DEFAULT 0,
	last_status TEXT NOT NULL DEFAULT '',
	last_error TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS quick_notes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	title TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL,
	kind TEXT NOT NULL DEFAULT 'note',
	pinned INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_quick_notes_user ON quick_notes(user_id, pinned DESC, updated_at DESC);

CREATE TABLE IF NOT EXISTS service_bookmarks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	url TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT 'General',
	icon_color TEXT NOT NULL DEFAULT '#0086e5',
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);
`
	if _, err := conn.Exec(schema); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}

	alterStatements := []struct {
		table  string
		column string
		ddl    string
	}{
		{"users", "role", "ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'admin'"},
		{"users", "totp_secret", "ALTER TABLE users ADD COLUMN totp_secret TEXT NOT NULL DEFAULT ''"},
		{"users", "totp_enabled", "ALTER TABLE users ADD COLUMN totp_enabled INTEGER NOT NULL DEFAULT 0"},
		{"users", "totp_pending_secret", "ALTER TABLE users ADD COLUMN totp_pending_secret TEXT NOT NULL DEFAULT ''"},
		{"sessions", "id", "ALTER TABLE sessions ADD COLUMN id TEXT NOT NULL DEFAULT ''"},
		{"sessions", "ip_address", "ALTER TABLE sessions ADD COLUMN ip_address TEXT NOT NULL DEFAULT ''"},
		{"sessions", "user_agent", "ALTER TABLE sessions ADD COLUMN user_agent TEXT NOT NULL DEFAULT ''"},
		{"sessions", "access_tier", "ALTER TABLE sessions ADD COLUMN access_tier TEXT NOT NULL DEFAULT 'public'"},
		{"sessions", "last_seen_at", "ALTER TABLE sessions ADD COLUMN last_seen_at INTEGER NOT NULL DEFAULT 0"},
		{"notifications", "dismissed", "ALTER TABLE notifications ADD COLUMN dismissed INTEGER NOT NULL DEFAULT 0"},
	}

	for _, stmt := range alterStatements {
		exists, err := columnExists(conn, stmt.table, stmt.column)
		if err != nil {
			return fmt.Errorf("check column %s.%s: %w", stmt.table, stmt.column, err)
		}
		if !exists {
			if _, err := conn.Exec(stmt.ddl); err != nil {
				return fmt.Errorf("alter %s.%s: %w", stmt.table, stmt.column, err)
			}
		}
	}

	if _, err := conn.Exec(`
		UPDATE sessions
		SET id = substr(token_hash, 1, 16)
		WHERE id = '';
		UPDATE sessions
		SET last_seen_at = created_at
		WHERE last_seen_at = 0;
		CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
	`); err != nil {
		return fmt.Errorf("backfill sessions columns: %w", err)
	}

	return nil
}

func columnExists(conn *sql.DB, table, column string) (bool, error) {
	rows, err := conn.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid int
		var name, colType string
		var notNull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
