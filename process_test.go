// File: "process_test.go"
// Проверки процессных требований: артефакты, гейты, трассировка.

package cdialog

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rootFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// spec: INV-005
func Test_Process_NoCGO(t *testing.T) {
	gomod := rootFile(t, "go.mod")
	if strings.Contains(gomod, "libdialog") || strings.Contains(gomod, "ncurses") {
		t.Fatal("go.mod must not depend on libdialog/ncurses")
	}
	_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if strings.Contains(rootFile(t, path), `import "C"`) {
			t.Errorf("%s imports C", path)
		}
		return nil
	})
}

// spec: REQ-API-002
func Test_Process_NoGlobalState(t *testing.T) {
	fset := gotoken.NewFileSet()
	pkgs, err := goparser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{
		"Version": true, "ErrNoTTY": true, "ErrNotWidget": true,
		"ErrNilCommand": true, "helpText": true, "sampleRC": true,
	}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != gotoken.VAR {
					continue
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, name := range vs.Names {
						if !allowed[name.Name] {
							t.Errorf("unexpected package global %q", name.Name)
						}
					}
				}
			}
		}
	}
}

// spec: REQ-CHG-001
func Test_Process_Decisions(t *testing.T) {
	dec := rootFile(t, "doc/ai/quality/DECISIONS.md")
	for _, id := range []string{"D-01", "D-02", "D-03", "D-04"} {
		if !strings.Contains(dec, id) {
			t.Errorf("DECISIONS missing %s", id)
		}
	}
	if !strings.Contains(dec, "ПРИНЯТО") {
		t.Error("DECISIONS missing status")
	}
}

// spec: REQ-CHG-002
func Test_Process_SpecVersion(t *testing.T) {
	ver := strings.TrimSpace(rootFile(t, "VERSION.txt"))
	if !strings.Contains(rootFile(t, "doc/SPEC/SPEC.md"), "Версия: "+ver) {
		t.Error("SPEC version mismatch")
	}
	if !strings.Contains(rootFile(t, "doc/ai/STATE.md"), "Версия: "+ver) {
		t.Error("STATE version mismatch")
	}
}

// spec: REQ-AUD-001
func Test_Process_AuditRegistry(t *testing.T) {
	reg := rootFile(t, "doc/ai/audit/README.md")
	if !strings.Contains(reg, "0001") || !strings.Contains(reg, "Реестр") {
		t.Error("audit registry incomplete")
	}
	aud := rootFile(t, "doc/ai/audit/0001.docs-completeness.md")
	for _, need := range []string{"A-01", "High", "Диспозиция", "Проверка устранения"} {
		if !strings.Contains(aud, need) {
			t.Errorf("audit missing %q", need)
		}
	}
}

// spec: REQ-AUD-002
func Test_Process_AuditVerification(t *testing.T) {
	aud := rootFile(t, "doc/ai/audit/0001.docs-completeness.md")
	if !strings.Contains(aud, "docs-completeness: OK") ||
		!strings.Contains(aud, "make matrix") {
		t.Error("audit has no verification evidence")
	}
}

// spec: REQ-DEF-001
func Test_Process_BugReports(t *testing.T) {
	for _, f := range []string{"doc/ai/bugs/0001.menu-height.md", "doc/ai/bugs/0002.no-tty-fini.md"} {
		s := rootFile(t, f)
		for _, need := range []string{"Симптом", "Первопричина", "Регресс"} {
			if !strings.Contains(s, need) {
				t.Errorf("%s missing %q", f, need)
			}
		}
	}
}

// spec: REQ-DEF-002
func Test_Process_CAPA(t *testing.T) {
	if !strings.Contains(rootFile(t, "doc/ai/audit/0001.docs-completeness.md"), "Повторно") &&
		!strings.Contains(rootFile(t, "doc/ai/audit/0001.docs-completeness.md"), "остаточные") {
		t.Error("no CAPA/lesson evidence")
	}
}

// spec: REQ-DOC-002
func Test_Process_ManualScreenshots(t *testing.T) {
	manual := rootFile(t, "doc/release/cdialog.md")
	widgets := []string{"menu", "checklist", "radiolist", "inputmenu",
		"buildlist", "treeview", "inputbox", "passwordbox", "form",
		"mixedform", "passwordform", "textbox", "editbox", "tailbox",
		"tailboxbg", "fselect", "dselect", "calendar", "timebox",
		"rangebox", "gauge", "mixedgauge", "pause", "programbox",
		"progressbox", "prgbox", "yesno", "msgbox", "infobox"}
	for _, w := range widgets {
		ref := "images/" + w + ".png"
		if !strings.Contains(manual, ref) {
			t.Errorf("manual missing %s", ref)
		}
		if _, err := os.Stat(filepath.Join("doc/release", ref)); err != nil {
			t.Errorf("missing image %s: %v", ref, err)
		}
	}
	if !strings.Contains(manual, "{width=") {
		t.Error("manual has no image widths")
	}
}

// spec: REQ-OBS-001
func Test_Process_Diagnostics(t *testing.T) {
	if !strings.Contains(helpText, "Usage:") || !strings.Contains(helpText, "--menu") {
		t.Error("help incomplete")
	}
	if Version == "" {
		t.Error("version empty")
	}
}

// spec: REQ-OBS-002
func Test_Process_ExitCodes(t *testing.T) {
	codes := map[int]bool{0: true, 1: true, 2: true, 3: true, 5: true, 130: true, 255: true}
	for c := range codes {
		if got := envCode(&Command{}, c); got != c {
			t.Errorf("code %d changed to %d", c, got)
		}
	}
}

// spec: REQ-OBS-003
func Test_Process_SecretsAndStderr(t *testing.T) {
	// Пароль по умолчанию не эхом: проверяется UI-тестом, здесь - отсутствие
	// пароля в справке/сообщениях.
	if strings.Contains(helpText, "secret") {
		t.Error("help leaks secret")
	}
}

// spec: REQ-OBS-004
func Test_Process_NoTTYGate(t *testing.T) {
	s := rootFile(t, "tests/no-tty.sh")
	if !strings.Contains(s, "255") || !strings.Contains(s, "no tty") {
		t.Error("no-tty gate incomplete")
	}
}

// spec: REQ-QA-001
func Test_Process_QAGates(t *testing.T) {
	mk := rootFile(t, "Makefile")
	for _, target := range []string{"fmt-check:", "vet:", "test:", "test-race:", "check:"} {
		if !strings.Contains(mk, target) {
			t.Errorf("Makefile missing %s", target)
		}
	}
}

// spec: REQ-QA-002
func Test_Process_MatrixGate(t *testing.T) {
	s := rootFile(t, "tests/matrix-dialog.sh")
	for _, need := range []string{"not found", "case_run", "matrix: pass="} {
		if !strings.Contains(s, need) {
			t.Errorf("matrix missing %q", need)
		}
	}
}

// spec: REQ-ROLE-001
func Test_Process_RoleAndReview(t *testing.T) {
	if !strings.Contains(rootFile(t, "AGENTS.md"), "Автор") {
		t.Error("role policy missing")
	}
	spec := rootFile(t, "doc/SPEC/SPEC.md")
	if !strings.Contains(spec, "ревью") && !strings.Contains(spec, "приёмка") {
		t.Error("review policy missing")
	}
	if !strings.Contains(rootFile(t, "doc/ai/audit/0001.docs-completeness.md"), "Владелец: Автор") {
		t.Error("audit has no owner")
	}
}

// spec: REQ-BUILD-001
func Test_Process_BuildPillars(t *testing.T) {
	if _, err := os.Stat("VERSION.txt"); err != nil {
		t.Error("VERSION.txt missing")
	}
	if !strings.Contains(rootFile(t, "Makefile"), "CGO_ENABLED=0") {
		t.Error("build must be static: CGO_ENABLED=0 missing in Makefile")
	}
}

// spec: REQ-DOC-003
func Test_Process_CodeDocrefs(t *testing.T) {
	var bad []string
	_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if strings.Contains(rootFile(t, path), "doc/ai") {
			bad = append(bad, path)
		}
		return nil
	})
	if len(bad) > 0 {
		t.Errorf("references to doc/ai in product code: %v", bad)
	}
}

// spec: REQ-DOC-004
func Test_Process_IdeaArtifact(t *testing.T) {
	idea := rootFile(t, "IDEA.md")
	if !strings.Contains(idea, "<!-- idea:principles -->") || !strings.Contains(idea, "<!-- idea:spec-map -->") {
		t.Error("IDEA.md must contain idea:principles and idea:spec-map blocks")
	}
	pdf, err := os.ReadFile("IDEA.pdf")
	if err != nil {
		t.Fatalf("IDEA.pdf: %v", err)
	}
	if len(pdf) == 0 {
		t.Error("IDEA.pdf is empty")
	}
	// Отпечаток в PDF — глифы (ToUnicode CMap), поэтому проверка
	// текстового слоя через pdftotext (как в idea_check); без
	// pdftotext — SKIP (гейт idea-check покрывает).
	pt, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not found; fingerprint check covered by make idea-check")
	}
	out, err := exec.Command(pt, "IDEA.pdf", "-").Output()
	if err != nil {
		t.Fatalf("pdftotext: %v", err)
	}
	sum := sha256.Sum256([]byte(idea))
	want := "IDEA-SHA256:" + hex.EncodeToString(sum[:])
	if !strings.Contains(string(out), want) {
		t.Errorf("IDEA.pdf is stale: fingerprint %s not found", want)
	}
}
