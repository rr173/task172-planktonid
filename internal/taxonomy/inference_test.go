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
