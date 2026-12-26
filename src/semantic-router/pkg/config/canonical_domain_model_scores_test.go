package config

import (
	"strings"
	"testing"
)

const domainModelScoresDocument = `version: v0.5
providers:
  defaults:
    model: small
  models:
    - name: small
      backend_refs:
        - name: local
          provider: openai-compatible
          endpoint: 127.0.0.1:8000
    - name: large
      backend_refs:
        - name: local
          provider: openai-compatible
          endpoint: 127.0.0.1:8001
recipes:
  - name: default
    signals:
      domains:
        - name: business
          model_scores:
            - model: small
              score: 0.2
            - model: %s
              score: 1.0
    decisions:
      - name: business_route
        rules:
          operator: OR
          conditions:
            - type: domain
              name: business
        algorithm:
          type: static
        modelRefs:
          - model: small
            use_reasoning: false
          - model: large
            use_reasoning: false
`

// A score for a model the document does not declare never matches a
// candidate, so the static selector would silently fall back to the first
// modelRef instead of the model the operator scored highest.
func TestDomainModelScoresRejectUnknownModel(t *testing.T) {
	_, err := ParseYAMLBytes([]byte(strings.Replace(domainModelScoresDocument, "%s", "lareg", 1)))
	if err == nil {
		t.Fatal("expected model_scores naming an undeclared model to be rejected")
	}
	for _, want := range []string{"business", `"lareg"`, "model_scores"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not mention %s", err, want)
		}
	}
}

func TestDomainModelScoresAcceptDeclaredModel(t *testing.T) {
	if _, err := ParseYAMLBytes([]byte(strings.Replace(domainModelScoresDocument, "%s", "large", 1))); err != nil {
		t.Fatalf("model_scores naming a declared model was rejected: %v", err)
	}
}

// A routing-only fragment names models the document it lands in declares.
func TestDomainModelScoresSkipRoutingOnlyFragment(t *testing.T) {
	document := `version: v0.5
recipes:
  - name: default
    signals:
      domains:
        - name: business
          model_scores:
            - model: declared-elsewhere
              score: 0.9
`
	if _, err := ParseYAMLBytes([]byte(document)); err != nil {
		t.Fatalf("routing-only fragment was rejected: %v", err)
	}
}
