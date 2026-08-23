package service

import (
	"os"
	"testing"
	"time"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/store"
)

// TestPersistenceAcrossReopen 验证 SQLite 持久化与重启恢复：
// 写入样本与候选后关闭数据库，重开读取必须一致。
func TestPersistenceAcrossReopen(t *testing.T) {
	path := t.TempDir() + "/reopen.db"
	defer os.Remove(path)

	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(st)

	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "持久化键",
		Group: "测试",
		Rules: []model.KeyRule{{Taxon: "甲属", SupportKinds: []string{"shell"}}},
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

	// 写入：特征 + 推断。
	if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind: "shell", Label: "壳体"}, key.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.InferRound(sp.ID, key.ID); err != nil {
		t.Fatal(err)
	}
	st.Close()

	// 重开：样本与候选必须可读。
	st2, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	svc2 := New(st2)
	got, err := svc2.Specimens.Get(sp.ID)
	if err != nil {
		t.Fatalf("reopen get: %v", err)
	}
	if got.Status != model.SpecPendingObservation {
		t.Fatalf("reopen status mismatch: %s", got.Status)
	}
	feats, err := svc2.Evidence.ListFeatures(sp.ID)
	if err != nil || len(feats) != 1 {
		t.Fatalf("reopen features: %v / %d", err, len(feats))
	}
	if _, err := svc2.Recover(); err != nil {
		t.Fatalf("recover: %v", err)
	}
}

// TestRecoverRestoresPendingReviewCandidates 锁定重启恢复不变量：
// Recover 必须恢复 pending_review 候选（超界降级或支持证据不足、待复核），
// 而非 plausible 候选（强候选，不属待复核队列）。
// 复用时同时存在两种状态的候选：恢复后仅应出现 pending_review 一项。
func TestRecoverRestoresPendingReviewCandidates(t *testing.T) {
	path := t.TempDir() + "/recover.db"
	defer os.Remove(path)

	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(st)

	// 两条规则：甲属需 2 条 shell/spine 支持 -> plausible；
	// 乙属仅 spine 支持（1 条 < 2）-> pending_review（支持证据不足）。
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "恢复键",
		Group: "测试",
		Rules: []model.KeyRule{
			{Taxon: "甲属", SupportKinds: []string{"shell", "spine"}},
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
	if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind: "spine", Label: "棘刺"}, key.ID); err != nil {
		t.Fatal(err)
	}
	cands, _, err := svc.InferRound(sp.ID, key.ID)
	if err != nil {
		t.Fatal(err)
	}
	var pending, plausible *model.TaxonCandidate
	for _, c := range cands {
		switch c.Status {
		case model.CandPendingReview:
			pending = c
		case model.CandPlausible:
			plausible = c
		}
	}
	if pending == nil || plausible == nil {
		t.Fatalf("expect one plausible + one pending_review candidate, got %+v", cands)
	}

	// 关闭并重开，验证恢复仅命中 pending_review 候选。
	st.Close()
	st2, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	svc2 := New(st2)
	rep, err := svc2.Recover()
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if len(rep.RestoredCandidates) != 1 {
		t.Fatalf("recover must restore exactly 1 pending_review candidate, got %d: %v",
			len(rep.RestoredCandidates), rep.RestoredCandidates)
	}
	if rep.RestoredCandidates[0] != pending.ID {
		t.Fatalf("recover restored wrong candidate: got %s want pending_review %s (plausible=%s)",
			rep.RestoredCandidates[0], pending.ID, plausible.ID)
	}
	// 队列与恢复同源：复核队列也必须只列出 pending_review 候选。
	queue, err := svc2.Review.Queue()
	if err != nil {
		t.Fatalf("queue: %v", err)
	}
	if len(queue) != 1 || queue[0].Candidate.ID != pending.ID {
		t.Fatalf("review queue must list only the pending_review candidate, got %+v", queue)
	}
}

func TestNewKeyRoundBindsVersionAndReopensSpecimen(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/round.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "round key",
		Group: "测试",
		Rules: []model.KeyRule{{Taxon: "甲属", SupportKinds: []string{"shell"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sp, err := svc.Specimens.Create(model.CreateSpecimenInput{
		Researcher:  "tester",
		Station:     "T02",
		CollectedAt: time.Now().Add(-time.Hour),
		DepthM:      5,
	}, key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Specimens.SubmitForReview(sp.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	newKey, _, err := svc.NewKeyRound(sp.ID, key.ID, model.CreateKeyVersionInput{
		Name:  "round key v2",
		Rules: []model.KeyRule{{Taxon: "乙属", SupportKinds: []string{"shell"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Specimens.Get(sp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.KeyVersion != newKey.Version || got.Status != model.SpecPendingObservation {
		t.Fatalf("new round binding mismatch: key=%d status=%s want key=%d status=%s", got.KeyVersion, got.Status, newKey.Version, model.SpecPendingObservation)
	}
}
