package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/phantom-mbx1/schemapulse/internal/analyzer"
	"github.com/phantom-mbx1/schemapulse/internal/config"
)

const sarifSchema = "https://json.schemastore.org/sarif-2.1.0.json"

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string          `json:"name"`
	InformationURI string          `json:"informationUri"`
	Rules          []sarifRuleDesc `json:"rules,omitempty"`
}

type sarifRuleDesc struct {
	ID               string             `json:"id"`
	ShortDescription sarifMessage       `json:"shortDescription"`
	DefaultConfig    sarifDefaultConfig `json:"defaultConfiguration"`
}

type sarifDefaultConfig struct {
	Level string `json:"level"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           sarifRegion           `json:"region"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

func sarifLevel(sev config.Severity) string {
	switch strings.ToUpper(string(sev)) {
	case "HIGH":
		return "error"
	case "MEDIUM":
		return "warning"
	default:
		return "note"
	}
}

func normalizeURI(p string) string {
	trimmed := strings.TrimSpace(p)
	trimmed = strings.ReplaceAll(trimmed, "\\", "/")
	clean := filepath.ToSlash(trimmed)
	return strings.TrimPrefix(clean, "./")
}

// WriteSARIF writes a SARIF 2.1.0 report for GitHub Code Scanning and CI tools.
func WriteSARIF(w io.Writer, res *analyzer.Result) error {
	seenRules := make(map[string]bool)
	var ruleDescs []sarifRuleDesc
	results := make([]sarifResult, 0, len(res.Findings))

	for _, f := range res.Findings {
		level := sarifLevel(f.Severity)
		if !seenRules[f.RuleID] {
			seenRules[f.RuleID] = true
			title := f.Title
			if title == "" {
				title = f.RuleID
			}
			ruleDescs = append(ruleDescs, sarifRuleDesc{
				ID:               f.RuleID,
				ShortDescription: sarifMessage{Text: title},
				DefaultConfig:    sarifDefaultConfig{Level: level},
			})
		}

		msg := f.Message
		if f.Remediation != "" {
			msg = fmt.Sprintf("%s Remediation: %s", msg, f.Remediation)
		}

		line := f.Line
		if line < 1 {
			line = 1
		}

		locs := []sarifLocation{
			{
				PhysicalLocation: sarifPhysicalLocation{
					ArtifactLocation: sarifArtifactLocation{URI: normalizeURI(f.File)},
					Region:           sarifRegion{StartLine: line},
				},
			},
		}

		results = append(results, sarifResult{
			RuleID:    f.RuleID,
			Level:     level,
			Message:   sarifMessage{Text: msg},
			Locations: locs,
		})
	}

	log := sarifLog{
		Schema:  sarifSchema,
		Version: "2.1.0",
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name:           "SchemaPulse",
						InformationURI: "https://github.com/phantom-mbx1/schemapulse",
						Rules:          ruleDescs,
					},
				},
				Results: results,
			},
		},
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(log)
}
