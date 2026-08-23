// Package specimen 实现样本模块：管理观察卡片生命周期、
// 输入校验与状态机流转。样本是鉴定流程的主对象。
package specimen

import (
	"task172-planktonid/internal/model"
	"task172-planktonid/internal/store"
)

// Service 提供样本领域的业务操作。
type Service struct {
	st *store.Store
}

// New 创建样本服务。
func New(st *store.Store) *Service { return &Service{st: st} }

// Create 创建样本观察卡片并绑定当前分类键版本。
func (s *Service) Create(in model.CreateSpecimenInput, keyID string) (*model.Specimen, error) {
	if in.Researcher == "" || in.Station == "" {
		return nil, ErrMissingRequired
	}
	kv, err := s.st.LatestKeyVersion(keyID)
	if err != nil {
		return nil, err
	}
	if kv == 0 {
		return nil, model.ErrNotFound
	}
	return s.st.CreateSpecimen(in, kv)
}

// Get 取样本详情。
func (s *Service) Get(id string) (*model.Specimen, error) { return s.st.GetSpecimen(id) }

// List 分页列出样本。
func (s *Service) List(status string, page model.Page) ([]*model.Specimen, int, error) {
	return s.st.ListSpecimens(status, page)
}

// Update 编辑样本（封存样本禁止编辑）。
func (s *Service) Update(id string, in model.UpdateSpecimenInput) (*model.Specimen, error) {
	if in.Station == "" {
		return nil, ErrMissingRequired
	}
	return s.st.UpdateSpecimen(id, in)
}

// Seal 封存样本（终止编辑与复核）。
func (s *Service) Seal(id, by string) (*model.Specimen, error) {
	return s.st.SetSpecimenStatus(id, model.SpecSealed, by, "sealed by "+by)
}

// SubmitForReview 提交复核：待观察 -> 待复核。
func (s *Service) SubmitForReview(id, by string) (*model.Specimen, error) {
	return s.st.SetSpecimenStatus(id, model.SpecPendingReview, by, "submitted for review")
}

// BindKeyVersion binds a newly published classification-key version and
// reopens the specimen for a fresh observation/inference round.
func (s *Service) BindKeyVersion(id string, version int, by string) (*model.Specimen, error) {
	return s.st.BindSpecimenKeyVersion(id, version-1, by)
}

// AddImage 上传图像引用（哈希去重合并）。返回是否命中既有哈希。
func (s *Service) AddImage(id, hash, fileName string, size int64, uploader string) (*model.ImageRef, bool, error) {
	sp, err := s.st.GetSpecimen(id)
	if err != nil {
		return nil, false, err
	}
	if sp.Sealed() {
		return nil, false, model.ErrSealed
	}
	if hash == "" {
		return nil, false, ErrMissingRequired
	}
	ref, err := s.st.AddImage(id, hash, fileName, size, uploader)
	if err != nil {
		return nil, false, err
	}
	// 合并判定：返回的引用所属样本与目标样本不同，或哈希早已存在。
	merged := ref.SpecimenID != id
	return ref, merged, nil
}
