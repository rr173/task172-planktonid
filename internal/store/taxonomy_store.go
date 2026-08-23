package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// CreateKey 创建分类键（v1）。
func (s *Store) CreateKey(in model.CreateKeyInput) (*model.ClassificationKey, error) {
	k := &model.ClassificationKey{
		ID:        "key-" + randSuffix(),
		Version:   1,
		Name:      in.Name,
		Group:     in.Group,
		Rules:     in.Rules,
		CreatedAt: time.Now().UTC(),
	}
	rulesJSON, err := marshal(k.Rules)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(
		`INSERT INTO classification_keys(id, version, name, group_name, rules_json, created_at) VALUES(?,?,?,?,?,?)`,
		k.ID, k.Version, k.Name, k.Group, rulesJSON, fmtTime(k.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return k, nil
}

// GetKey 取指定版本的分类键；version<=0 取最新版本。
func (s *Store) GetKey(id string, version int) (*model.ClassificationKey, error) {
	var row *sql.Row
	if version <= 0 {
		row = s.db.QueryRow(
			`SELECT id, version, name, group_name, rules_json, created_at FROM classification_keys WHERE id=? ORDER BY version DESC LIMIT 1`, id)
	} else {
		row = s.db.QueryRow(
			`SELECT id, version, name, group_name, rules_json, created_at FROM classification_keys WHERE id=? AND version=?`, id, version)
	}
	k, err := scanKey(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return k, nil
}

// LatestKeyVersion 返回分类键最新版本号（不存在则 0）。
func (s *Store) LatestKeyVersion(id string) (int, error) {
	var v int
	err := s.db.QueryRow(`SELECT COALESCE(MAX(version),0) FROM classification_keys WHERE id=?`, id).Scan(&v)
	return v, err
}

// ListKeys 列出所有分类键（每个键仅最新版本）。
func (s *Store) ListKeys() ([]*model.ClassificationKey, error) {
	rows, err := s.db.Query(
		`SELECT id, version, name, group_name, rules_json, created_at
		 FROM classification_keys k
		 WHERE version = (SELECT MAX(version) FROM classification_keys k2 WHERE k2.id=k.id)
		 ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ClassificationKey
	for rows.Next() {
		k, err := scanKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// CreateKeyVersion 为分类键发布新版本（旧版本行保留）。
func (s *Store) CreateKeyVersion(id string, in model.CreateKeyVersionInput) (*model.ClassificationKey, error) {
	latest, err := s.LatestKeyVersion(id)
	if err != nil {
		return nil, err
	}
	base, err := s.GetKey(id, latest)
	if err != nil {
		return nil, err
	}
	k := &model.ClassificationKey{
		ID:        id,
		Version:   latest + 1,
		Name:      in.Name,
		Group:     base.Group,
		Rules:     in.Rules,
		CreatedAt: time.Now().UTC(),
	}
	if k.Name == "" {
		k.Name = base.Name
	}
	rulesJSON, err := marshal(k.Rules)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(
		`INSERT INTO classification_keys(id, version, name, group_name, rules_json, created_at) VALUES(?,?,?,?,?,?)`,
		k.ID, k.Version, k.Name, k.Group, rulesJSON, fmtTime(k.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return k, nil
}

// scanKey 从行扫描分类键。
func scanKey(scanner interface {
	Scan(dest ...any) error
}) (*model.ClassificationKey, error) {
	var k model.ClassificationKey
	var rulesJSON, ct string
	if err := scanner.Scan(&k.ID, &k.Version, &k.Name, &k.Group, &rulesJSON, &ct); err != nil {
		return nil, err
	}
	if err := unmarshal(rulesJSON, &k.Rules); err != nil {
		return nil, err
	}
	k.CreatedAt = parseTime(ct)
	return &k, nil
}
