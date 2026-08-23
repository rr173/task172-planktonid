package evidence_test

import (
	"errors"
	"testing"
	"time"

	"task172-planktonid/internal/evidence"
	"task172-planktonid/internal/model"
	"task172-planktonid/internal/service"
	"task172-planktonid/internal/store"
)

// linkScenario 在内存数据库中搭起两个样本：
// 样本 A 含一个候选与一个特征；样本 B 含一个特征。
// 返回证据服务、样本 A 的候选、样本 A 的特征、样本 B 的特征。
func linkScenario(t *testing.T) (*evidence.Service, string, string, string) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	svc := service.New(st)

	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "测试键",
		Group: "测试",
		Rules: []model.KeyRule{{Taxon: "甲属", SupportKinds: []string{"shell"}}},
	})
	if err != nil {
		t.Fatalf("create key: %v", err)
	}

	mkSpecimen := func() (*model.Specimen, *model.MorphologicalFeature) {
		sp, err := svc.Specimens.Create(model.CreateSpecimenInput{
			Researcher:  "tester",
			Station:     "T01",
			CollectedAt: time.Now().Add(-time.Hour),
			DepthM:      10,
		}, key.ID)
		if err != nil {
			t.Fatalf("create specimen: %v", err)
		}
		feat, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind: "shell", Label: "壳体"}, key.ID)
		if err != nil {
			t.Fatalf("add feature: %v", err)
		}
		return sp, feat
	}

	spA, featA := mkSpecimen()
	_, featB := mkSpecimen()

	// 单特征支持 → 推断引擎产出待复核候选。
	cands, _, err := svc.InferRound(spA.ID, key.ID)
	if err != nil {
		t.Fatalf("infer: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("expect at least one candidate")
	}
	return svc.Evidence, cands[0].ID, featA.ID, featB.ID
}

// TestLinkEvidenceRejectsCrossSample 验证跨样本证据引用被拒绝：
// 样本 A 的候选只能引用样本 A 的特征，引用样本 B 的特征必须
// 返回 ErrCrossReference 且不落盘。
func TestLinkEvidenceRejectsCrossSample(t *testing.T) {
	es, candID, featAID, featBID := linkScenario(t)

	// 同样本特征：建链成功。
	link, err := es.LinkEvidence(candID, featAID, model.RelSupporting)
	if err != nil {
		t.Fatalf("same-sample link must succeed, got %v", err)
	}
	if link.FeatureID != featAID || link.Relation != model.RelSupporting {
		t.Fatalf("unexpected link: %+v", link)
	}

	// 跨样本特征：必须被拒绝。
	_, err = es.LinkEvidence(candID, featBID, model.RelSupporting)
	if !errors.Is(err, model.ErrCrossReference) {
		t.Fatalf("cross-sample link must return ErrCrossReference, got %v", err)
	}

	// 确认跨样本链接未落盘：候选证据树不应包含样本 B 的特征。
	links, err := es.EvidenceForCandidate(candID)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range links {
		if l.FeatureID == featBID {
			t.Fatalf("cross-sample link was persisted: %+v", l)
		}
	}
}

// TestLinkEvidenceRejectsInvalidRelation 验证非法关系被拒绝。
func TestLinkEvidenceRejectsInvalidRelation(t *testing.T) {
	es, candID, featAID, _ := linkScenario(t)
	if _, err := es.LinkEvidence(candID, featAID, "ambiguous"); !errors.Is(err, evidence.ErrInvalidAnnotation) {
		t.Fatalf("invalid relation must return ErrInvalidAnnotation, got %v", err)
	}
}
