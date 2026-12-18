// File: "process_debt_test.go"
// Process checks for tech debt management (SPEC-T, REQ-DEBT-001..008).

package cdialog

import (
	"os"
	"strings"
	"testing"
)

// spec: REQ-DEBT-001, REQ-DEBT-003, REQ-DEBT-005, REQ-DEBT-006, AC-DEBT-01, AC-DEBT-02
func Test_Process_DebtRegistry(t *testing.T) {
	reg := rootFile(t, "doc/ai/debt/TECH-DEBT.md")
	for _, tok := range []string{"DEBT-SUMMARY:BEGIN", "### TD-001", "- Статус:", "- Приоритет:"} {
		if !strings.Contains(reg, tok) {
			t.Errorf("registry missing %q", tok)
		}
	}
	for _, name := range []string{"doc/SPEC/SPEC-T-debt.md", "templates/debt.md", "tests/debt-gate.sh"} {
		if _, err := os.Stat(name); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
}

// spec: REQ-DEBT-002, REQ-DEBT-004, REQ-DEBT-007, REQ-DEBT-008
func Test_Process_DebtRules(t *testing.T) {
	text := rootFile(t, "doc/SPEC/SPEC-T-debt.md")
	for _, tok := range []string{"FIFO", "Красный флаг", "ПЕРЕДАНО", "Подтверждение"} {
		if !strings.Contains(text, tok) {
			t.Errorf("SPEC-T missing %q", tok)
		}
	}
}

// EOF: "process_debt_test.go"
