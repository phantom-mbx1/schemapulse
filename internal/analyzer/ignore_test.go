package analyzer

import "testing"

func TestDisabledRulesForStatement(t *testing.T) {
	sqlSpecific := "-- schemapulse:disable PG012, pg008\nALTER TABLE orders ADD CONSTRAINT chk_total CHECK (total >= 0);"
	got := DisabledRulesForStatement(sqlSpecific)
	if !isRuleDisabledInline(got, "PG012") || !isRuleDisabledInline(got, "PG008") {
		t.Fatalf("expected PG012 and PG008 to be disabled, got %+v", got)
	}
	if isRuleDisabledInline(got, "PG001") {
		t.Fatalf("expected PG001 to remain enabled, got %+v", got)
	}

	sqlAll := "-- schemapulse:disable\nDROP TABLE legacy_events;"
	gotAll := DisabledRulesForStatement(sqlAll)
	if !isRuleDisabledInline(gotAll, "PG002") || !isRuleDisabledInline(gotAll, "PG011") {
		t.Fatalf("expected all rules to be disabled, got %+v", gotAll)
	}

	sqlUnrelated := "SELECT 1; -- schemapulse:disable PG002"
	if gotNone := DisabledRulesForStatement(sqlUnrelated); len(gotNone) != 0 {
		t.Fatalf("expected no leading directives for non-comment line, got %+v", gotNone)
	}
}
