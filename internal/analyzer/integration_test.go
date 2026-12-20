package analyzer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phantom-mbx1/schemapulse/internal/config"
	"github.com/phantom-mbx1/schemapulse/internal/dialect/postgres"
	"github.com/phantom-mbx1/schemapulse/internal/rules"
)

func writeSQLFile(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPG011InsideTransactionBlock(t *testing.T) {
	dir := t.TempDir()
	sql := `BEGIN;
CREATE INDEX CONCURRENTLY idx_users_email ON users (email);
COMMIT;
`
	writeSQLFile(t, dir, "0001_tx_concurrent.sql", sql)
	a := New(postgres.New(), rules.DefaultRules(), config.Default())
	res, err := a.Analyze(dir)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	var found bool
	for _, f := range res.Findings {
		if f.RuleID == "PG011" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected PG011 finding inside BEGIN/COMMIT, got %+v", res.Findings)
	}
}

func TestInlineDisableSuppressionEndToEnd(t *testing.T) {
	dir := t.TempDir()
	sql := `-- schemapulse:disable PG001
CREATE INDEX idx_orders_user_id ON orders (user_id);

-- schemapulse:disable
DROP TABLE legacy_audit;
`
	writeSQLFile(t, dir, "0002_suppressed.sql", sql)
	a := New(postgres.New(), rules.DefaultRules(), config.Default())
	res, err := a.Analyze(dir)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	for _, f := range res.Findings {
		if f.RuleID == "PG001" || f.RuleID == "PG002" {
			t.Fatalf("expected %s to be suppressed inline, got finding %+v", f.RuleID, f)
		}
	}
}
