package analyzer

import (
	"regexp"
	"strings"
)

var disableDirectiveRe = regexp.MustCompile(`(?im)--\s*schemapulse:disable(?:-next-line)?(?:\s+([A-Za-z0-9_,\s-]+))?`)

// DisabledRulesForStatement parses inline ignore directives present in the
// statement's leading comments or RawSQL header. Returning nil means no rules
// are suppressed; an empty non-nil map (or sentinel "*") means all rules are disabled.
func DisabledRulesForStatement(rawSQL string) map[string]bool {
	var disabled map[string]bool
	for _, line := range strings.Split(rawSQL, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, "--") {
			break
		}
		matches := disableDirectiveRe.FindAllStringSubmatch(trimmed, -1)
		for _, m := range matches {
			if disabled == nil {
				disabled = make(map[string]bool)
			}
			spec := ""
			if len(m) > 1 {
				spec = strings.TrimSpace(m[1])
			}
			if spec == "" {
				disabled["*"] = true
				continue
			}
			for _, part := range strings.Split(spec, ",") {
				id := strings.ToUpper(strings.TrimSpace(part))
				if id != "" {
					disabled[id] = true
				}
			}
		}
	}
	return disabled
}

func isRuleDisabledInline(disabled map[string]bool, ruleID string) bool {
	if len(disabled) == 0 {
		return false
	}
	if disabled["*"] {
		return true
	}
	return disabled[strings.ToUpper(strings.TrimSpace(ruleID))]
}
