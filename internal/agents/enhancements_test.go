package agents

import "testing"

func TestReviewerIndependence(t *testing.T) {
	rev := ProviderConfig{Provider: "openai", Model: "same-model"}
	cfg := AgentsConfig{FOR: ProviderConfig{Provider: "openai", Model: "same-model"}, Reviewer: &rev}
	if err := ValidateReviewerIndependence(cfg); err == nil {
		t.Fatal("same reviewer/FOR model should fail")
	}
	cfg.FOR.Model = "other"
	if err := ValidateReviewerIndependence(cfg); err != nil {
		t.Fatalf("distinct model should pass: %v", err)
	}
	cfg.Reviewer.Model = ""
	if err := ValidateReviewerIndependence(cfg); err != nil {
		t.Fatalf("unknown reviewer model warn-only: %v", err)
	}
}
