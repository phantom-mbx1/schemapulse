package reporter

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/phantom-mbx1/schemapulse/internal/analyzer"
	"github.com/phantom-mbx1/schemapulse/internal/config"
	"github.com/phantom-mbx1/schemapulse/internal/rules"
)

func TestWriteSARIF(t *testing.T) {
	res := &analyzer.Result{
		Findings: []rules.Finding{
			{
				RuleID:      "PG012",
				Title:       "Adding CHECK or UNIQUE constraint without NOT VALID or USING INDEX",
				Severity:    config.SeverityHigh,
				File:        `migrations\0014_constraints.sql`,
				Line:        12,
				Message:     "Missing NOT VALID.",
				Remediation: "Add NOT VALID first.",
			},
		},
	}

	var buf bytes.Buffer
	if err := WriteSARIF(&buf, res); err != nil {
		t.Fatalf("WriteSARIF failed: %v", err)
	}

	var parsed struct {
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name string `json:"name"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID    string `json:"ruleId"`
				Level     string `json:"level"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct {
							URI string `json:"uri"`
						} `json:"artifactLocation"`
						Region struct {
							StartLine int `json:"startLine"`
						} `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}

	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid SARIF JSON: %v", err)
	}
	if parsed.Version != "2.1.0" {
		t.Fatalf("expected SARIF 2.1.0, got %q", parsed.Version)
	}
	if len(parsed.Runs) != 1 || parsed.Runs[0].Tool.Driver.Name != "SchemaPulse" {
		t.Fatalf("unexpected SARIF runs: %+v", parsed.Runs)
	}
	if len(parsed.Runs[0].Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(parsed.Runs[0].Results))
	}
	r := parsed.Runs[0].Results[0]
	if r.RuleID != "PG012" || r.Level != "error" {
		t.Fatalf("unexpected result: %+v", r)
	}
	loc := r.Locations[0].PhysicalLocation
	if loc.ArtifactLocation.URI != "migrations/0014_constraints.sql" || loc.Region.StartLine != 12 {
		t.Fatalf("unexpected location: %+v", loc)
	}
}
