package taxonomy

import (
	"testing"
	"time"

	"task172-planktonid/internal/model"
)

func TestEngineTwoFeaturesSupportPlausible(t *testing.T) {
	key := &model.ClassificationKey{
		Version: 1,
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell", "spine"},
				ExcludeKinds: []string{"colony"},
				Ranges:       []model.MeasureRange{{Kind: "shell", Min: 20, Max: 80}},
			},
		},
	}
	feats := []*model.MorphologicalFeature{
		{ID: "f1", Kind: "shell", Label: "壳体"},
		{ID: "f2", Kind: "spine", Label: "棘刺"},
	}
	e := NewEngine()
	cands, _, err := e.Run(Inference{SpecimenID: "s1", Key: key, Features: feats})
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 1 {
		t.Fatalf("expect 1 candidate, got %d", len(cands))
	}
	if cands[0].Status != model.CandPlausible {
		t.Fatalf("two supporting features should be plausible, got %s", cands[0].Status)
	}
}

func TestEngineOutOfRangeDowngrades(t *testing.T) {
	key := &model.ClassificationKey{
		Version: 1,
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell"},
				Ranges:       []model.MeasureRange{{Kind: "shell", Min: 20, Max: 80}},
			},
		},
	}
	feats := []*model.MorphologicalFeature{
		{
			ID: "f1", Kind: "shell", Label: "壳体",
			Measurements: []model.Measurement{{Value: 120, Unit: "µm"}},
		},
	}
	e := NewEngine()
	cands, _, err := e.Run(Inference{Key: key, Features: feats})
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 1 {
		t.Fatalf("expect 1 candidate, got %d", len(cands))
	}
	if cands[0].Status != model.CandPendingReview {
		t.Fatalf("out-of-range measurement should downgrade to pending_review, got %s", cands[0].Status)
	}
}

// TestEngineMillimeterHonorsMicronRange 锁定业务不变量：
// 毫米测量值必须遵循微米范围。键区间为 [20, 80] µm，
// 0.05 mm = 50 µm 落在区间内（应当 plausible），0.1 mm = 100 µm
// 超界（应当降级为 pending_review）。修复前 mm 被当作 µm 直接比较，
// 两者都会被错判为 plausible。
func TestEngineMillimeterHonorsMicronRange(t *testing.T) {
	key := &model.ClassificationKey{
		Version: 1,
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell", "spine"},
				Ranges:       []model.MeasureRange{{Kind: "shell", Min: 20, Max: 80}},
			},
		},
	}

	// 0.05 mm = 50 µm，落在 [20, 80] 内 → plausible。
	// 两条支持特征满足 plausible 门槛，让测量范围成为决定性因素。
	inRange := []*model.MorphologicalFeature{
		{
			ID: "f1", Kind: "shell", Label: "壳体",
			Measurements: []model.Measurement{{Value: 0.05, Unit: "mm"}},
		},
		{ID: "f2", Kind: "spine", Label: "棘刺"},
	}
	e := NewEngine()
	cands, _, err := e.Run(Inference{Key: key, Features: inRange})
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 1 || cands[0].Status != model.CandPlausible {
		c := (*model.TaxonCandidate)(nil)
		if len(cands) == 1 {
			c = cands[0]
		}
		t.Fatalf("0.05mm (=50µm, in range) should be plausible, got %+v", c)
	}

	// 0.1 mm = 100 µm，超出 [20, 80] → pending_review。
	outRange := []*model.MorphologicalFeature{
		{
			ID: "f2", Kind: "shell", Label: "壳体",
			Measurements: []model.Measurement{{Value: 0.1, Unit: "mm"}},
		},
	}
	cands2, _, err := e.Run(Inference{Key: key, Features: outRange})
	if err != nil {
		t.Fatal(err)
	}
	if len(cands2) != 1 || cands2[0].Status != model.CandPendingReview {
		c := (*model.TaxonCandidate)(nil)
		if len(cands2) == 1 {
			c = cands2[0]
		}
		t.Fatalf("0.1mm (=100µm, out of range) should downgrade to pending_review, got %+v", c)
	}
}

func TestEngineExcludeRejects(t *testing.T) {
	key := &model.ClassificationKey{
		Version: 1,
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell"},
				ExcludeKinds: []string{"colony"},
			},
		},
	}
	feats := []*model.MorphologicalFeature{
		{ID: "f1", Kind: "shell", Label: "壳体"},
		{ID: "f2", Kind: "colony", Label: "细胞群"},
	}
	e := NewEngine()
	cands, _, err := e.Run(Inference{Key: key, Features: feats})
	if err != nil {
		t.Fatal(err)
	}
	if cands[0].Status != model.CandRejected {
		t.Fatalf("exclude hit should reject, got %s", cands[0].Status)
	}
}

func TestToMicron(t *testing.T) {
	if got := ToMicron(1, "mm"); got != 1000 {
		t.Fatalf("1mm should be 1000 µm, got %v", got)
	}
	if got := ToMicron(500, "nm"); got != 0.5 {
		t.Fatalf("500nm should be 0.5 µm, got %v", got)
	}
	if got := ToMicron(2.5, "µm"); got != 2.5 {
		t.Fatalf("µm passes through, got %v", got)
	}
}

func TestValidateKey(t *testing.T) {
	bad := []model.KeyRule{{Taxon: "x", SupportKinds: []string{"wing"}}}
	if err := ValidateKey(bad); err == nil {
		t.Fatal("unknown feature kind in key must fail validation")
	}
	badRange := []model.KeyRule{{
		Taxon: "x", Ranges: []model.MeasureRange{{Kind: "shell", Min: 80, Max: 20}},
	}}
	if err := ValidateKey(badRange); err == nil {
		t.Fatal("inverted range must fail validation")
	}
	_ = time.Now
}
