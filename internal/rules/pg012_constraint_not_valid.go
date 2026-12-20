package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/phantom-mbx1/schemapulse/internal/config"
	"github.com/phantom-mbx1/schemapulse/internal/dialect"
)

var (
	addConstraintRe = regexp.MustCompile(`(?is)\bALTER\s+TABLE\b[^;]*\bADD\s+(?:CONSTRAINT\s+([A-Za-z0-9_."]+)\s+)?(CHECK|UNIQUE)\b`)
	notValidRe      = regexp.MustCompile(`(?is)\bNOT\s+VALID\b`)
	usingIndexRe    = regexp.MustCompile(`(?is)\bUNIQUE\s+USING\s+INDEX\b`)
)

type pg012ConstraintNotValid struct{}

func NewPG012ConstraintNotValid() Rule { return &pg012ConstraintNotValid{} }

func (r *pg012ConstraintNotValid) ID() string { return "PG012" }

func (r *pg012ConstraintNotValid) Title() string {
	return "Adding CHECK or UNIQUE constraint without NOT VALID or USING INDEX"
}

func (r *pg012ConstraintNotValid) DefaultSeverity() config.Severity { return config.SeverityHigh }

func (r *pg012ConstraintNotValid) Evaluate(stmt dialect.Statement) []Finding {
	sql := strings.TrimSpace(stmt.Normalized)
	if sql == "" {
		sql = strings.TrimSpace(stmt.RawSQL)
	}

	m := addConstraintRe.FindStringSubmatch(sql)
	if len(m) < 3 {
		return nil
	}

	kind := strings.ToUpper(m[2])
	if kind == "CHECK" && notValidRe.MatchString(sql) {
		return nil
	}
	if kind == "UNIQUE" && usingIndexRe.MatchString(sql) {
		return nil
	}

	obj := strings.Trim(m[1], "\"")
	if obj == "" {
		obj = stmt.ObjectName
	}
	if obj == "" {
		obj = strings.ToLower(kind) + "_constraint"
	}

	remediation := "Add CHECK constraints with NOT VALID, then run VALIDATE CONSTRAINT in a separate migration."
	if kind == "UNIQUE" {
		remediation = "Create a UNIQUE INDEX CONCURRENTLY first, then attach it with ADD CONSTRAINT ... UNIQUE USING INDEX <index_name>."
	}

	return []Finding{
		{
			RuleID:      r.ID(),
			Title:       r.Title(),
			Severity:    r.DefaultSeverity(),
			File:        stmt.File,
			Line:        stmt.Line,
			Object:      obj,
			Message:     fmt.Sprintf("ALTER TABLE adds a %s constraint without deferring table validation/locking.", kind),
			Remediation: remediation,
			Statement:   stmt.RawSQL,
		},
	}
}
