package rules_test

import (
	"testing"

	"github.com/phantom-mbx1/schemapulse/internal/dialect"
	"github.com/phantom-mbx1/schemapulse/internal/dialect/postgres"
	"github.com/phantom-mbx1/schemapulse/internal/rules"
)

func TestPG007SetNotNull(t *testing.T) {
	adapter := postgres.New()
	stmts, err := adapter.ParseStatements("0010_nn.sql", "ALTER TABLE orders ALTER COLUMN customer_id SET NOT NULL;")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if len(stmts) != 1 || stmts[0].Kind != dialect.KindAlterTable {
		t.Fatalf("unexpected parsed statements: %+v", stmts)
	}

	r := rules.NewPG007SetNotNull()
	findings := r.Evaluate(stmts[0])
	if len(findings) != 1 || findings[0].RuleID != "PG007" {
		t.Fatalf("expected 1 PG007 finding, got %+v", findings)
	}
}

func TestPG008DropIndex(t *testing.T) {
	adapter := postgres.New()
	r := rules.NewPG008DropIndex()

	cases := []struct {
		name       string
		sql        string
		wantObject string
		wantFinds  int
	}{
		{name: "plain drop", sql: "DROP INDEX idx_users_email;", wantObject: "idx_users_email", wantFinds: 1},
		{name: "if exists cascade", sql: "drop index if exists public.idx_users_email cascade;", wantObject: "public.idx_users_email", wantFinds: 1},
		{name: "concurrently", sql: "DROP INDEX CONCURRENTLY idx_users_email;", wantFinds: 0},
		{name: "concurrently if exists", sql: "DROP INDEX CONCURRENTLY IF EXISTS idx_users_email;", wantFinds: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stmts, err := adapter.ParseStatements("0011_drop_idx.sql", tc.sql)
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			if len(stmts) != 1 || stmts[0].Kind != dialect.KindDropIndex {
				t.Fatalf("unexpected parsed statements: %+v", stmts)
			}

			findings := r.Evaluate(stmts[0])
			if len(findings) != tc.wantFinds {
				t.Fatalf("expected %d PG008 findings, got %+v", tc.wantFinds, findings)
			}
			if tc.wantFinds == 1 {
				f := findings[0]
				if f.RuleID != "PG008" || f.Severity != r.DefaultSeverity() || f.Object != tc.wantObject || f.Line != 1 {
					t.Fatalf("unexpected PG008 finding: %+v", f)
				}
			}
		})
	}
}

func TestPG008IgnoresOtherStatements(t *testing.T) {
	adapter := postgres.New()
	stmts, err := adapter.ParseStatements("0012_other.sql", "DROP TABLE old_sessions; CREATE INDEX idx_a ON a (b);")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	r := rules.NewPG008DropIndex()
	for _, stmt := range stmts {
		if findings := r.Evaluate(stmt); len(findings) != 0 {
			t.Fatalf("expected no PG008 findings for %q, got %+v", stmt.RawSQL, findings)
		}
	}
}

func TestDefaultRulesIncludesPG008(t *testing.T) {
	for _, r := range rules.DefaultRules() {
		if r.ID() == "PG008" {
			return
		}
	}
	t.Fatalf("expected DefaultRules to include PG008")
}

func TestPG009RenameObject(t *testing.T) {
	adapter := postgres.New()
	r := rules.NewPG009RenameObject()

	stmts, err := adapter.ParseStatements(
		"0012_rename.sql",
		"ALTER TABLE orders RENAME COLUMN total_cents TO amount_cents; ALTER TABLE legacy_events RENAME TO audit_events; SELECT 1;",
	)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if len(stmts) != 3 {
		t.Fatalf("expected 3 statements, got %d", len(stmts))
	}

	colFindings := r.Evaluate(stmts[0])
	if len(colFindings) != 1 || colFindings[0].RuleID != "PG009" || colFindings[0].Object != "orders.total_cents" {
		t.Fatalf("expected PG009 finding for orders.total_cents, got %+v", colFindings)
	}

	tblFindings := r.Evaluate(stmts[1])
	if len(tblFindings) != 1 || tblFindings[0].RuleID != "PG009" || tblFindings[0].Object != "legacy_events" {
		t.Fatalf("expected PG009 finding for legacy_events, got %+v", tblFindings)
	}

	if safe := r.Evaluate(stmts[2]); len(safe) != 0 {
		t.Fatalf("expected no findings for SELECT, got %+v", safe)
	}
}

func TestPG011ConcurrentInTx(t *testing.T) {
	adapter := postgres.New()
	r := rules.NewPG011ConcurrentInTx()

	inTxStmts, err := adapter.ParseStatements(
		"0013_tx_idx.sql",
		"CREATE INDEX CONCURRENTLY idx_orders_user ON orders (user_id); DROP INDEX CONCURRENTLY IF EXISTS idx_orders_old;",
	)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if len(inTxStmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(inTxStmts))
	}

	inTxStmts[0].InTransaction = true
	findings := r.Evaluate(inTxStmts[0])
	if len(findings) != 1 || findings[0].RuleID != "PG011" {
		t.Fatalf("expected PG011 finding inside transaction, got %+v", findings)
	}

	inTxStmts[1].InTransaction = false
	if got := r.Evaluate(inTxStmts[1]); len(got) != 0 {
		t.Fatalf("expected no PG011 finding outside transaction, got %+v", got)
	}
}

func TestPG012ConstraintNotValid(t *testing.T) {
	adapter := postgres.New()
	r := rules.NewPG012ConstraintNotValid()

	cases := []struct {
		name    string
		sql     string
		wantHit bool
	}{
		{
			name:    "check_without_not_valid",
			sql:     "ALTER TABLE orders ADD CONSTRAINT chk_total CHECK (total >= 0);",
			wantHit: true,
		},
		{
			name:    "check_with_not_valid",
			sql:     "ALTER TABLE orders ADD CONSTRAINT chk_total CHECK (total >= 0) NOT VALID;",
			wantHit: false,
		},
		{
			name:    "unique_without_using_index",
			sql:     "ALTER TABLE users ADD CONSTRAINT uq_users_email UNIQUE (email);",
			wantHit: true,
		},
		{
			name:    "unique_with_using_index",
			sql:     "ALTER TABLE users ADD CONSTRAINT uq_users_email UNIQUE USING INDEX idx_users_email;",
			wantHit: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stmts, err := adapter.ParseStatements("0014_constraints.sql", tc.sql)
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			findings := r.Evaluate(stmts[0])
			if tc.wantHit && (len(findings) != 1 || findings[0].RuleID != "PG012") {
				t.Fatalf("expected PG012 finding, got %+v", findings)
			}
			if !tc.wantHit && len(findings) != 0 {
				t.Fatalf("expected no PG012 finding, got %+v", findings)
			}
		})
	}
}
