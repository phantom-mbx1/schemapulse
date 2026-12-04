package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/phantom-mbx1/schemapulse/internal/config"
	"github.com/phantom-mbx1/schemapulse/internal/dialect"
)

var (
	renameColumnRe = regexp.MustCompile(`(?i)\bRENAME\s+COLUMN\s+([A-Za-z0-9_."]+)\s+TO\s+([A-Za-z0-9_."]+)`)
	renameTableRe  = regexp.MustCompile(`(?i)^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?([A-Za-z0-9_."]+)\s+RENAME\s+TO\s+([A-Za-z0-9_."]+)`)
)

type pg009RenameObject struct{}

func NewPG009RenameObject() Rule { return &pg009RenameObject{} }

func (r *pg009RenameObject) ID() string { return "PG009" }

func (r *pg009RenameObject) Title() string {
	return "RENAME COLUMN or RENAME TABLE during deployment"
}

func (r *pg009RenameObject) DefaultSeverity() config.Severity { return config.SeverityMedium }

func (r *pg009RenameObject) Evaluate(stmt dialect.Statement) []Finding {
	sql := strings.TrimSpace(stmt.Normalized)
	if sql == "" {
		sql = strings.TrimSpace(stmt.RawSQL)
	}

	if m := renameColumnRe.FindStringSubmatch(sql); len(m) >= 3 {
		oldCol := strings.Trim(m[1], "\"")
		newCol := strings.Trim(m[2], "\"")
		obj := oldCol
		if stmt.ObjectName != "" {
			obj = stmt.ObjectName + "." + oldCol
		}
		return []Finding{
			{
				RuleID:      r.ID(),
				Title:       r.Title(),
				Severity:    r.DefaultSeverity(),
				File:        stmt.File,
				Line:        stmt.Line,
				Object:      obj,
				Message:     fmt.Sprintf("Renaming column %q to %q in place can break running application instances during rolling deployments.", obj, newCol),
				Remediation: "Use an expand-and-contract migration: add the new column, dual-write/backfill, switch application reads/writes, then drop the old column.",
				Statement:   stmt.RawSQL,
			},
		}
	}

	if m := renameTableRe.FindStringSubmatch(sql); len(m) >= 3 {
		oldTable := strings.Trim(m[1], "\"")
		newTable := strings.Trim(m[2], "\"")
		return []Finding{
			{
				RuleID:      r.ID(),
				Title:       r.Title(),
				Severity:    r.DefaultSeverity(),
				File:        stmt.File,
				Line:        stmt.Line,
				Object:      oldTable,
				Message:     fmt.Sprintf("Renaming table %q to %q in place can break running application instances during rolling deployments.", oldTable, newTable),
				Remediation: "Use an expand-and-contract rollout (or temporary view/compat layer) before retiring the old table name.",
				Statement:   stmt.RawSQL,
			},
		}
	}

	return nil
}
