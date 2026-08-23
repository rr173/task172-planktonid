package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// CreateFeature 为样本追加形态特征（样本必须存在且未封存）。
func (s *Store) CreateFeature(specimenID string, in model.CreateFeatureInput) (*model.MorphologicalFeature, error) {
	sp, err := s.GetSpecimen(specimenID)
	if err != nil {
		return nil, err
	}
	if sp.Sealed() {
		return nil, model.ErrSealed
	}
	f := &model.MorphologicalFeature{
		ID:          "fea-" + randSuffix(),
		SpecimenID:  specimenID,
		Kind:        in.Kind,
		Label:       in.Label,
		Description: in.Description,
		Status:      model.FeatUnannotated,
		CreatedAt:   time.Now().UTC(),
	}
	_, err = s.db.Exec(
		`INSERT INTO features(id, specimen_id, kind, label, description, status, annotator, annotated_at, created_at)
		 VALUES(?,?,?,?,?,?,'',NULL,?)`,
		f.ID, f.SpecimenID, f.Kind, f.Label, f.Description, f.Status, fmtTime(f.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// GetFeature 取特征（含测量值列表）。
func (s *Store) GetFeature(id string) (*model.MorphologicalFeature, error) {
	row := s.db.QueryRow(
		`SELECT id, specimen_id, kind, label, description, status, annotator, annotated_at, created_at FROM features WHERE id=?`, id)
	var f model.MorphologicalFeature
	var aa sql.NullString
	var ct string
	if err := row.Scan(&f.ID, &f.SpecimenID, &f.Kind, &f.Label, &f.Description, &f.Status, &f.Annotator, &aa, &ct); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	if aa.Valid {
		t := parseTime(aa.String)
		f.AnnotatedAt = &t
	}
	f.CreatedAt = parseTime(ct)
	f.Measurements, _ = s.ListMeasurements(f.ID)
	return &f, nil
}

// ListFeatures 列出样本的全部特征。
func (s *Store) ListFeatures(specimenID string) ([]*model.MorphologicalFeature, error) {
	rows, err := s.db.Query(
		`SELECT id, specimen_id, kind, label, description, status, annotator, annotated_at, created_at FROM features WHERE specimen_id=? ORDER BY created_at ASC`, specimenID)
	if err != nil {
		return nil, err
	}
	type rowT struct {
		f  model.MorphologicalFeature
		aa sql.NullString
	}
	var tmp []rowT
	for rows.Next() {
		var r rowT
		var ct string
		if err := rows.Scan(&r.f.ID, &r.f.SpecimenID, &r.f.Kind, &r.f.Label, &r.f.Description, &r.f.Status, &r.f.Annotator, &r.aa, &ct); err != nil {
			rows.Close()
			return nil, err
		}
		r.f.CreatedAt = parseTime(ct)
		tmp = append(tmp, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close() // 关闭结果集后再加载测量，避免 SQLite 单连接嵌套查询死锁

	out := make([]*model.MorphologicalFeature, 0, len(tmp))
	for _, r := range tmp {
		if r.aa.Valid {
			t := parseTime(r.aa.String)
			r.f.AnnotatedAt = &t
		}
		r.f.Measurements, _ = s.ListMeasurements(r.f.ID)
		out = append(out, &r.f)
	}
	return out, nil
}

// AnnotateFeature 对特征做支持/排除标注；已标注特征可覆盖（记录审计）。
func (s *Store) AnnotateFeature(id string, in model.AnnotateInput) (*model.MorphologicalFeature, error) {
	f, err := s.GetFeature(id)
	if err != nil {
		return nil, err
	}
	if f.Status == in.Status {
		return f, nil
	}
	from := f.Status
	now := time.Now().UTC()
	if _, err := s.db.Exec(
		`UPDATE features SET status=?, annotator=?, annotated_at=? WHERE id=?`,
		in.Status, in.By, fmtTime(now), id,
	); err != nil {
		return nil, err
	}
	f.Status = in.Status
	f.Annotator = in.By
	f.AnnotatedAt = &now
	s.AppendAudit("feature", id, from, in.Status, in.By, in.Note)
	return f, nil
}

// AddMeasurement 追加测量值，单位统一归一化。
func (s *Store) AddMeasurement(featureID string, in model.AddMeasurementInput) (*model.Measurement, error) {
	if _, err := s.GetFeature(featureID); err != nil {
		return nil, err
	}
	m := &model.Measurement{
		ID:        "msr-" + randSuffix(),
		FeatureID: featureID,
		Value:     in.Value,
		Unit:      model.NormalizeUnit(in.Unit),
		Measurer:  in.Measurer,
		At:        time.Now().UTC(),
	}
	_, err := s.db.Exec(
		`INSERT INTO measurements(id, feature_id, value, unit, measurer, at) VALUES(?,?,?,?,?,?)`,
		m.ID, m.FeatureID, m.Value, m.Unit, m.Measurer, fmtTime(m.At),
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// ListMeasurements 列出特征测量值。
func (s *Store) ListMeasurements(featureID string) ([]model.Measurement, error) {
	rows, err := s.db.Query(
		`SELECT id, feature_id, value, unit, measurer, at FROM measurements WHERE feature_id=? ORDER BY at ASC`, featureID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Measurement
	for rows.Next() {
		var m model.Measurement
		var at string
		if err := rows.Scan(&m.ID, &m.FeatureID, &m.Value, &m.Unit, &m.Measurer, &at); err != nil {
			return nil, err
		}
		m.At = parseTime(at)
		out = append(out, m)
	}
	return out, rows.Err()
}
