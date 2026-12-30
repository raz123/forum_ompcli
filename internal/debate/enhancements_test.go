package debate

import (
	"encoding/json"
	"strings"
	"testing"

	"forum_ompcli/internal/evidence"
)

func TestEvidenceReliabilityCapCases(t *testing.T) {
	if c := EvidenceReliabilityCap(nil, SideFor); c != 1 {
		t.Fatalf("empty cap=%v want 1", c)
	}
	full := []evidence.Entry{{Side: SideFor, Locus: "Book 1 ch.2"}, {Side: SideFor, Locus: "sec 3"}, {Side: SideAgainst}}
	if c := EvidenceReliabilityCap(full, SideFor); c != 1 {
		t.Fatalf("full cap=%v want 1", c)
	}
	partial := []evidence.Entry{{Side: SideFor, Locus: "x"}, {Side: SideFor, LocusMissing: true}}
	if c := EvidenceReliabilityCap(partial, SideFor); c != 0.5 {
		t.Fatalf("partial cap=%v want 0.5", c)
	}
	if c := EvidenceReliabilityCap([]evidence.Entry{{Side: SideFor, LocusMissing: true}}, SideFor); c != 0 {
		t.Fatalf("none cap=%v want 0", c)
	}
}

func TestCreateWithReviewerModelProvenance(t *testing.T) {
	e := NewEngine(t.TempDir())
	cfg := testConfig("reviewer-model-test")
	cfg.Agents = map[string]AgentConfig{
		SideFor:    {Provider: "mock", Model: "for-model"},
		"REVIEWER": {Model: "reviewer-model"},
	}
	if _, err := e.Create(cfg); err != nil {
		t.Fatalf("create with REVIEWER model: %v", err)
	}
	s, err := e.Load("reviewer-model-test")
	if err != nil {
		t.Fatalf("load with REVIEWER model: %v", err)
	}
	if got := s.Config.Agents["REVIEWER"].Model; got != "reviewer-model" {
		t.Fatalf("reviewer model persisted=%q", got)
	}
	bad := testConfig("reviewer-same-model")
	bad.Agents = map[string]AgentConfig{
		SideFor:    {Provider: "mock", Model: "same"},
		"REVIEWER": {Model: "same"},
	}
	if _, err := e.Create(bad); err == nil {
		t.Fatal("reviewer model equal to FOR model should be rejected")
	}
}

func TestLocusMissingFlagging(t *testing.T) {
	sub := Submission{Evidence: []EvidenceInput{
		{ID: "E1", Claim: "c", Source: "s", EvidenceType: "textual"},
		{ID: "E2", Claim: "c", Source: "s", EvidenceType: "empirical", Locus: "ch.1"},
		{ID: "E3", Claim: "c", Source: "s", EvidenceType: "philosophical"},
	}}
	if err := NormalizeSubmission(&sub, 1, nil); err != nil {
		t.Fatal(err)
	}
	if !sub.Evidence[0].LocusMissing || sub.Evidence[1].LocusMissing || sub.Evidence[2].LocusMissing {
		t.Fatalf("locus_missing flags=%v,%v,%v", sub.Evidence[0].LocusMissing, sub.Evidence[1].LocusMissing, sub.Evidence[2].LocusMissing)
	}
}

func TestChallengeAndBallotValidationUnits(t *testing.T) {
	sub := subFor("s", 2, SideFor, false)
	sub.EvidenceChallenges = []EvidenceChallenge{{EvidenceID: "X", DisputeType: "bogus", Reason: ""}}
	if err := ValidateSubmission(sub, "s", 2, SideFor); err == nil || !strings.Contains(err.Error(), "dispute_type") {
		t.Fatalf("bad enum err=%v", err)
	}
	b := ballot(SideFor, VoteFor, cs(5, 5, 5, 5), cs(5, 5, 5, 5))
	b.Rationale = "no citations here"
	if err := ValidateBallotCitation(b, []string{"FOR-R01-E01"}); err == nil {
		t.Fatal("ballot without citation/evidence id should fail")
	}
	b.Rationale = "see FOR-R01-E01"
	if err := ValidateBallotCitation(b, []string{"FOR-R01-E01"}); err != nil {
		t.Fatalf("citing ballot err=%v", err)
	}
}

func TestEngineChallengePriorRoundOnly(t *testing.T) {
	e := NewEngine(t.TempDir())
	mustCreate(t, e, testConfig("challenge-test"))
	if _, err := e.Advance("challenge-test"); err != nil {
		t.Fatal(err)
	}
	evFor := EvidenceInput{ID: "FOR-R01-E01", Claim: "c", Source: "s", EvidenceType: "empirical"}
	evAgainst := EvidenceInput{ID: "AGAINST-R01-E01", Claim: "c", Source: "s", EvidenceType: "textual"}
	forSub := subFor("challenge-test", 1, SideFor, false, evFor)
	forSub.Questions = []string{"q1?"}
	if _, err := e.SubmitRound("challenge-test", subJSON(t, forSub)); err != nil {
		t.Fatal(err)
	}
	againstSub := subFor("challenge-test", 1, SideAgainst, false, evAgainst)
	againstSub.EvidenceChallenges = []EvidenceChallenge{{EvidenceID: "FOR-R01-E01", DisputeType: "unsupported", Reason: "same round not yet seen"}}
	if _, err := e.SubmitRound("challenge-test", subJSON(t, againstSub)); err == nil || !strings.Contains(err.Error(), "evidence_challenge") {
		t.Fatalf("same-round challenge should be rejected, err=%v", err)
	}
	if _, err := e.SubmitRound("challenge-test", subJSON(t, subFor("challenge-test", 1, SideAgainst, false, evAgainst))); err != nil {
		t.Fatal(err)
	}
	sess, err := e.Load("challenge-test")
	if err != nil {
		t.Fatal(err)
	}
	// locus_missing surfaced in ledger for textual without locus
	found := false
	for _, en := range sess.State.EvidenceLedger.Entries {
		if en.ID == "AGAINST-R01-E01" && en.LocusMissing {
			found = true
		}
	}
	if !found {
		t.Fatalf("ledger missing locus_missing: %+v", sess.State.EvidenceLedger.Entries)
	}
	if _, err := e.Advance("challenge-test"); err != nil {
		t.Fatal(err)
	}
	pkt, err := sess.BuildRoundPacket(SideAgainst)
	_ = pkt
	sess, _ = e.Load("challenge-test")
	pkt, err = sess.BuildRoundPacket(SideAgainst)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkt.UnansweredQuestions) != 1 {
		t.Fatalf("unanswered=%v", pkt.UnansweredQuestions)
	}
	r2 := subFor("challenge-test", 2, SideAgainst, false)
	r2.Rebuttal = "responding"
	r2.EvidenceChallenges = []EvidenceChallenge{{EvidenceID: "FOR-R01-E01", DisputeType: "overclaim", Reason: "overstates"}}
	if _, err := e.SubmitRound("challenge-test", subJSON(t, r2)); err != nil {
		t.Fatalf("prior-round challenge should pass: %v", err)
	}
	sess, _ = e.Load("challenge-test")
	if !sess.State.QuestionsAnsweredClaimed[SideAgainst] {
		t.Fatal("questions_answered_claimed not recorded")
	}
	// old JSON compat: unmarshal submission without new fields
	var legacy Submission
	if err := json.Unmarshal([]byte(`{"protocol_version":"1.0","session_id":"s","round":1,"side":"FOR","argument":"a","evidence":[{"id":"E1","claim":"c","source":"s","evidence_type":"empirical"}]}`), &legacy); err != nil {
		t.Fatalf("legacy JSON load: %v", err)
	}
}
