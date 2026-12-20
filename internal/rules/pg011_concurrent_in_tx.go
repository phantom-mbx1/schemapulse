package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/phantom-mbx1/schemapulse/internal/config"
	"github.com/phantom-mbx1/schemapulse/internal/dialect"
)

var (
	concurrentDDLRe = regexp.MustCompile(`(?is)\b(?:CREATE\s+(?:UNIQUE\s+)?INDEX\s+CONCURRENTLY|DROP\s+INDEX\s+(?:IF\s+EXISTS\s+)?CONCURRENTLY|REINDEX\s+(?:INDEX|TABLE|SCHEMA|DATABASE|SYSTEM)\s+(?:CONCURRENTLY\s+)?)`)
	txBoundaryRe    = regexp.MustCompile(`(?im)(?:^\s*(?:BEGIN|START\s+TRANSACTION)\b|;\s*(?:BEGIN|START\s+TRANSACTION)\b|\bCOMMIT\b)`)
	indexNameRe     = regexp.MustCompile(`(?i)\bINDEX\s+(?:CONCURRENTLY\s+)?(?:IF\s+(?:NOT\s+)?EXISTS\s+)?([A-Za-z0-9_."]+)`)
)

type pg011ConcurrentInTx struct{}

func NewPG011ConcurrentInTx() Rule { return &pg011ConcurrentInTx{} }

func (r *pg011ConcurrentInTx) ID() string { return "PG011" }

func (r *pg011ConcurrentInTx) Title() string {
	return "CONCURRENTLY DDL inside transaction block"
}

func (r *pg011ConcurrentInTx) DefaultSeverity() config.Severity { return config.SeverityHigh }

func (r *pg011ConcurrentInTx) Evaluate(stmt dialect.Statement) []Finding {
	sql := strings.TrimSpace(stmt.Normalized)
	if sql == "" {
		sql = strings.TrimSpace(stmt.RawSQL)
	}

	if !concurrentDDLRe.MatchString(sql) {
		return nil
	}
	if !stmt.InTransaction && !txBoundaryRe.MatchString(sql) && !txBoundaryRe.MatchString(stmt.RawSQL) {
		return nil
	}

	obj := stmt.ObjectName
	if m := indexNameRe.FindStringSubmatch(sql); len(m) >= 2 {
		obj = strings.Trim(m[1], "\"")
	}
	if obj == "" {
		obj = "concurrent_ddl"
	}

	return []Finding{
		{
			RuleID:      r.ID(),
			Title:       r.Title(),
			Severity:    r.DefaultSeverity(),
			File:        stmt.File,
			Line:        stmt.Line,
			Object:      obj,
			Message:     fmt.Sprintf("Concurrent DDL on %q cannot run inside an explicit BEGIN/COMMIT transaction block in PostgreSQL.", obj),
			Remediation: "Execute CONCURRENTLY index/reindex operations outside transaction blocks (e.g., autocommit or a separate non-transactional migration).",
			Statement:   stmt.RawSQL,
		},
	}
}
