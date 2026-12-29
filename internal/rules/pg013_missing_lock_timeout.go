package rules

import (
	"regexp"
	"strings"

	"github.com/phantom-mbx1/schemapulse/internal/config"
	"github.com/phantom-mbx1/schemapulse/internal/dialect"
)

var (
	lockTimeoutRe = regexp.MustCompile(`(?is)\bSET\s+(?:LOCAL\s+)?(?:lock_timeout|statement_timeout)\s*=`)
	ddlGuardRe    = regexp.MustCompile(`(?is)\b(?:ALTER\s+TABLE|CREATE\s+(?:UNIQUE\s+)?INDEX|DROP\s+(?:TABLE|INDEX)|TRUNCATE)\b`)
)

type pg013MissingLockTimeout struct{}

func NewPG013MissingLockTimeout() Rule { return &pg013MissingLockTimeout{} }

func (r *pg013MissingLockTimeout) ID() string { return "PG013" }

func (r *pg013MissingLockTimeout) Title() string {
	return "DDL without lock_timeout or statement_timeout guardrail"
}

func (r *pg013MissingLockTimeout) DefaultSeverity() config.Severity { return config.SeverityMedium }

func (r *pg013MissingLockTimeout) Evaluate(stmt dialect.Statement) []Finding {
	sql := strings.TrimSpace(stmt.RawSQL)
	if sql == "" || lockTimeoutRe.MatchString(sql) || !ddlGuardRe.MatchString(sql) {
		return nil
	}

	return []Finding{
		{
			RuleID:      r.ID(),
			Title:       r.Title(),
			Severity:    r.DefaultSeverity(),
			File:        stmt.File,
			Line:        stmt.Line,
			Message:     "Executing DDL without an explicit lock_timeout or statement_timeout can queue behind long-running queries.",
			Remediation: "Set lock_timeout (for example, SET LOCAL lock_timeout = '2s') before DDL statements in the migration or runner.",
			Statement:   stmt.RawSQL,
		},
	}
}
