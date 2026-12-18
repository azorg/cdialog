// File: "process_audit_test.go"
// Process checks for external audit (ai-rnd REGULATION §5.16).

package cdialog

import (
	"strings"
	"testing"
)

// spec: REQ-AUD-003, REQ-AUD-004, REQ-AUD-005
func Test_Process_AuditExternalTemplates(t *testing.T) {
	want := map[string][]string{
		"templates/external-audit.md": {
			"Учёт сессий", "План мероприятий", "первопричина", "upstream",
		},
		"templates/external-audit-report.md": {
			"AUDIT-REPORT-SHA256", "4.1", "Заимствованный код", "upstream",
		},
	}
	for name, tokens := range want {
		text := rootFile(t, name)
		for _, tok := range tokens {
			if !strings.Contains(text, tok) {
				t.Errorf("%s: missing %q", name, tok)
			}
		}
	}
}

// spec: REQ-DEF-001, REQ-AUD-004, REQ-AUD-006
func Test_Process_AuditBugTemplateUpstream(t *testing.T) {
	text := rootFile(t, "templates/bug.md")
	for _, tok := range []string{
		"Классификация", "UPSTREAM", "CORE", "MIXED",
		"Исходный заимствованный код", "Затронут ли исходный",
		"Уместно ли", "Вывод:",
	} {
		if !strings.Contains(text, tok) {
			t.Errorf("templates/bug.md: missing %q", tok)
		}
	}
}

// EOF: "process_audit_test.go"
