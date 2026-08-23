package review_test

import (
	"testing"
	"time"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/service"
	"task172-planktonid/internal/store"
)

// setup 用内存数据库搭起一个含候选的复核场景。
func setup(t *testing.T) (*service.Service, *model.TaxonCandidate) {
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
		Rules: []model.KeyRule{
			{Taxon: "甲属", SupportKinds: []string{"shell"}},
			{Taxon: "乙属", SupportKinds: []string{"spine"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	sp, err := svc.Specimens.Create(model.CreateSpecimenInput{
		Researcher:  "tester",
		Station:     "T01",
		CollectedAt: time.Now().Add(-time.Hour),
		DepthM:      10,
	}, key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind: "shell", Label: "壳体"}, key.ID); err != nil {
		t.Fatal(err)
	}
	cands, _, err := svc.InferRound(sp.ID, key.ID)
	if err != nil || len(cands) == 0 {
		t.Fatalf("infer: %v / %d", err, len(cands))
	}
	// 单特征支持 → 推断引擎已把候选置为 pending_review（待复核）。
	c := cands[0]
	if c.Status != model.CandPendingReview {
		t.Fatalf("expect pending_review candidate, got %s", c.Status)
	}
	// 让样本进入待复核。
	if _, err := svc.Specimens.SubmitForReview(sp.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Store.GetCandidate(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	return svc, got
}

func TestConflictingOpinionsCreateDispute(t *testing.T) {
	svc, c := setup(t)
	if _, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{
		Verdict: "confirm", Reason: "a", By: "rev1",
	}); err != nil {
		t.Fatal(err)
	}
	_, dispute, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{
		Verdict: "reject", Reason: "b", By: "rev2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if dispute == nil {
		t.Fatal("conflicting opinions must open a dispute")
	}
	if dispute.VerdictA == dispute.VerdictB {
		t.Fatalf("dispute must hold opposing verdicts, got %s/%s", dispute.VerdictA, dispute.VerdictB)
	}
	// 争议未决时禁止再提交对立意见。
	if _, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{
		Verdict: "confirm", By: "rev3",
	}); err == nil {
		t.Fatal("must reject review while dispute is open")
	}
}

func TestArbitrateResolvesAndDecides(t *testing.T) {
	svc, c := setup(t)
	_, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{Verdict: "confirm", By: "rev1"})
	if err != nil {
		t.Fatal(err)
	}
	_, d, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{Verdict: "reject", By: "rev2"})
	if err != nil {
		t.Fatal(err)
	}
	resolved, decided, err := svc.Review.Arbitrate(d.ID, model.ArbitrateInput{Arbitrator: "chief", Resolution: "confirm"})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != model.DisputeResolved {
		t.Fatalf("expect resolved, got %s", resolved.Status)
	}
	if decided.Status != model.CandConfirmed {
		t.Fatalf("expect confirmed, got %s", decided.Status)
	}
}

func TestAgreeingOpinionsDecideDirectly(t *testing.T) {
	svc, c := setup(t)
	_, _, decided, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{Verdict: "confirm", By: "rev1"})
	if err != nil {
		t.Fatal(err)
	}
	if decided != nil {
		t.Fatal("first opinion must not decide")
	}
	_, _, decided, err = svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{Verdict: "confirm", By: "rev2"})
	if err != nil {
		t.Fatal(err)
	}
	if decided == nil || decided.Status != model.CandConfirmed {
		t.Fatalf("two confirms must decide confirmed, got %+v", decided)
	}
}
