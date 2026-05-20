package usecase_test

import (
	"strings"
	"testing"

	"github.com/annenpolka/cclog/internal/usecase"
)

// Built via concatenation so the literal patterns are not present in source
// (GitHub push protection scans test files too).
var (
	awsKey = "AKIA" + "Z7XQABCDEFGHIJKL"
	ghPAT  = "ghp_" + "z9XaB3cYqLm0nPq2rTuVwXyZ5HjKpFdGsAaB"
)

func TestGenerateMarkdown_RedactsSecretsByDefault(t *testing.T) {
	md, err := usecase.GenerateMarkdownFromPath("../../testdata/redact/secrets_sample.jsonl")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if strings.Contains(md, awsKey) {
		t.Errorf("AWS key leaked into default output:\n%s", md)
	}
	if strings.Contains(md, ghPAT) {
		t.Errorf("GitHub PAT leaked into default output:\n%s", md)
	}
	if !strings.Contains(md, "[REDACTED:aws-access-token]") {
		t.Errorf("expected aws-access-token redaction placeholder, got:\n%s", md)
	}
	if !strings.Contains(md, "[REDACTED:github-pat]") {
		t.Errorf("expected github-pat redaction placeholder, got:\n%s", md)
	}
}

func TestGenerateMarkdown_NoRedactPreservesSecrets(t *testing.T) {
	md, err := usecase.GenerateMarkdownFromPath(
		"../../testdata/redact/secrets_sample.jsonl",
		usecase.Options{NoRedact: true},
	)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !strings.Contains(md, awsKey) {
		t.Errorf("NoRedact=true should preserve AWS key, got:\n%s", md)
	}
	if !strings.Contains(md, ghPAT) {
		t.Errorf("NoRedact=true should preserve GitHub PAT, got:\n%s", md)
	}
	if strings.Contains(md, "[REDACTED:") {
		t.Errorf("NoRedact=true should not emit placeholders, got:\n%s", md)
	}
}
