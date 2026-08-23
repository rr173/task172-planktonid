package model

import "testing"

func TestSpecimenStateMachine(t *testing.T) {
	sp := &Specimen{Status: SpecPendingObservation}
	if !sp.CanTransition(SpecPendingReview) {
		t.Fatal("pending_observation should allow -> pending_review")
	}
	if sp.CanTransition(SpecIdentified) {
		t.Fatal("pending_observation must NOT allow -> identified directly")
	}
	sp.Status = SpecPendingReview
	if !sp.CanTransition(SpecIdentified) || !sp.CanTransition(SpecInsufficient) {
		t.Fatal("pending_review should allow identified/insufficient")
	}
	sp.Status = SpecSealed
	if sp.CanTransition(SpecPendingReview) {
		t.Fatal("sealed must not transition")
	}
	if !sp.Sealed() {
		t.Fatal("sealed flag mismatch")
	}
}

func TestSpecimenAddImageDedupe(t *testing.T) {
	sp := &Specimen{ImageHashes: []string{"h1"}}
	if sp.AddImage("h1") {
		t.Fatal("duplicate hash must be rejected")
	}
	if !sp.AddImage("h2") {
		t.Fatal("new hash must be appended")
	}
	if len(sp.ImageHashes) != 2 {
		t.Fatalf("expect 2 hashes, got %d", len(sp.ImageHashes))
	}
}

func TestCandidateStateMachine(t *testing.T) {
	c := &TaxonCandidate{Status: CandPendingInference}
	if !c.CanTransition(CandPlausible) {
		t.Fatal("pending_inference -> plausible allowed")
	}
	c.Status = CandPlausible
	if !c.CanTransition(CandPendingReview) {
		t.Fatal("plausible -> pending_review allowed (降级)")
	}
	c.Status = CandPendingReview
	if !c.CanTransition(CandConfirmed) || !c.CanTransition(CandRejected) {
		t.Fatal("pending_review -> confirmed/rejected allowed")
	}
	if c.CanTransition(CandPendingInference) {
		t.Fatal("backward transition forbidden")
	}
}

func TestNormalizeUnit(t *testing.T) {
	if got := NormalizeUnit("um"); got != "µm" {
		t.Fatalf("expect µm, got %s", got)
	}
	if got := NormalizeUnit("mm"); got != "mm" {
		t.Fatalf("expect mm, got %s", got)
	}
	if got := NormalizeUnit("furlong"); got != "furlong" {
		t.Fatalf("unknown unit passes through")
	}
}

func TestValidVerdict(t *testing.T) {
	if !ValidVerdict("confirm") || !ValidVerdict("downgrade") || !ValidVerdict("reject") {
		t.Fatal("valid verdicts must pass")
	}
	if ValidVerdict("maybe") {
		t.Fatal("invalid verdict must fail")
	}
}

func TestValidFeatureKind(t *testing.T) {
	if !ValidFeatureKind("shell") || !ValidFeatureKind("colony") {
		t.Fatal("known kinds must pass")
	}
	if ValidFeatureKind("wing") {
		t.Fatal("unknown kind must fail")
	}
}
