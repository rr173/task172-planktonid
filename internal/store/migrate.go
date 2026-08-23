package store

import "fmt"

// migrate 执行幂等建表迁移。所有表采用 IF NOT EXISTS，
// 升级时在此追加 ALTER/CREATE 语句即可（本版本无破坏性变更）。
func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS specimens (
			id TEXT PRIMARY KEY,
			researcher TEXT NOT NULL,
			station TEXT NOT NULL,
			collected_at TEXT NOT NULL,
			depth_m REAL NOT NULL,
			sample_desc TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			key_version INTEGER NOT NULL DEFAULT 1,
			rev INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS specimen_images (
			id TEXT PRIMARY KEY,
			specimen_id TEXT NOT NULL REFERENCES specimens(id),
			hash TEXT NOT NULL UNIQUE,
			file_name TEXT NOT NULL DEFAULT '',
			size_bytes INTEGER NOT NULL DEFAULT 0,
			uploader TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_images_specimen ON specimen_images(specimen_id)`,
		`CREATE TABLE IF NOT EXISTS features (
			id TEXT PRIMARY KEY,
			specimen_id TEXT NOT NULL REFERENCES specimens(id),
			kind TEXT NOT NULL,
			label TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			annotator TEXT NOT NULL DEFAULT '',
			annotated_at TEXT,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_features_specimen ON features(specimen_id)`,
		`CREATE TABLE IF NOT EXISTS measurements (
			id TEXT PRIMARY KEY,
			feature_id TEXT NOT NULL REFERENCES features(id),
			value REAL NOT NULL,
			unit TEXT NOT NULL,
			measurer TEXT NOT NULL,
			at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_measurements_feature ON measurements(feature_id)`,
		`CREATE TABLE IF NOT EXISTS classification_keys (
			id TEXT NOT NULL,
			version INTEGER NOT NULL,
			name TEXT NOT NULL,
			group_name TEXT NOT NULL,
			rules_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			PRIMARY KEY (id, version)
		)`,
		`CREATE TABLE IF NOT EXISTS candidates (
			id TEXT PRIMARY KEY,
			specimen_id TEXT NOT NULL REFERENCES specimens(id),
			taxon TEXT NOT NULL,
			key_version INTEGER NOT NULL,
			status TEXT NOT NULL,
			score REAL NOT NULL,
			support_json TEXT NOT NULL,
			exclude_json TEXT NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_candidates_specimen ON candidates(specimen_id)`,
		`CREATE TABLE IF NOT EXISTS review_opinions (
			id TEXT PRIMARY KEY,
			candidate_id TEXT NOT NULL REFERENCES candidates(id),
			reviewer TEXT NOT NULL,
			verdict TEXT NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(candidate_id, reviewer)
		)`,
		`CREATE TABLE IF NOT EXISTS disputes (
			id TEXT PRIMARY KEY,
			candidate_id TEXT NOT NULL REFERENCES candidates(id),
			opinion_a TEXT NOT NULL,
			opinion_b TEXT NOT NULL,
			verdict_a TEXT NOT NULL,
			verdict_b TEXT NOT NULL,
			status TEXT NOT NULL,
			arbitrator TEXT NOT NULL DEFAULT '',
			resolution TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			resolved_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_disputes_candidate ON disputes(candidate_id)`,
		`CREATE TABLE IF NOT EXISTS conclusions (
			id TEXT PRIMARY KEY,
			specimen_id TEXT NOT NULL REFERENCES specimens(id),
			taxon TEXT NOT NULL,
			key_version INTEGER NOT NULL,
			status TEXT NOT NULL,
			snapshot_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			published_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_conclusions_specimen ON conclusions(specimen_id)`,
		`CREATE TABLE IF NOT EXISTS evidence_links (
			id TEXT PRIMARY KEY,
			candidate_id TEXT NOT NULL REFERENCES candidates(id),
			feature_id TEXT NOT NULL REFERENCES features(id),
			relation TEXT NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE(candidate_id, feature_id)
		)`,
		`CREATE TABLE IF NOT EXISTS audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			entity_type TEXT NOT NULL,
			entity_id TEXT NOT NULL,
			from_status TEXT NOT NULL DEFAULT '',
			to_status TEXT NOT NULL DEFAULT '',
			by_user TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			at TEXT NOT NULL
		)`,
	}
	for i, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate stmt %d: %w", i, err)
		}
	}
	return nil
}

// AuditEntry 是审计日志的领域视图。
type AuditEntry struct {
	ID         int64  `json:"id"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	ByUser     string `json:"by_user"`
	Note       string `json:"note"`
	At         string `json:"at"`
}

// AppendAudit 追加一条审计日志（幂等审计，不参与业务事务）。
func (s *Store) AppendAudit(entityType, entityID, from, to, by, note string) {
	_, _ = s.db.Exec(
		`INSERT INTO audit_log(entity_type, entity_id, from_status, to_status, by_user, note, at) VALUES(?,?,?,?,?,?,?)`,
		entityType, entityID, from, to, by, note, now(),
	)
}

// ListAudit 返回实体审计历史（倒序）。
func (s *Store) ListAudit(entityType, entityID string, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.Query(
		`SELECT id, entity_type, entity_id, from_status, to_status, by_user, note, at
		 FROM audit_log WHERE entity_type=? AND entity_id=? ORDER BY id DESC LIMIT ?`,
		entityType, entityID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.EntityType, &e.EntityID, &e.FromStatus, &e.ToStatus, &e.ByUser, &e.Note, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
