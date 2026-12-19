# Makefile для cdialog - Clear Dialog, простой Go-альтернативы dialog(1).
#
# Цели: make help. Бинарник собирается только в bin/.
# Версия из VERSION.txt и git-хеш подставляются линкером в cdialog.Version.

export LC_ALL = C

.DEFAULT_GOAL := all

PRJ          := github.com/azorg/cdialog
VERSION_FILE := VERSION.txt
VERSION      := $(shell cat $(VERSION_FILE) 2>/dev/null | tr -d '[:space:]')
GIT_HASH     := $(shell git rev-parse --short HEAD 2>/dev/null)
VERSION_STR  := $(VERSION)
ifneq ($(GIT_HASH),)
VERSION_STR  := $(VERSION)+$(GIT_HASH)
endif

GO       ?= go
OUTDIR   ?= bin
BIN      := $(OUTDIR)/cdialog
PREFIX   ?= /usr/local
DESTDIR  ?=
ARGS     ?=
LDFLAGS  := -s -w -X $(PRJ).Version=$(VERSION_STR)

COVER_FILE := test-cover.out
COVER_HTML := test-cover.html

.PHONY: all build run demo test test-race cover vet fmt simplify fmt-check \
	check ci install uninstall clean help readme readme-check code-docrefs secdev-check

help:
	@echo "cdialog $(VERSION_STR) - targets:"
	@echo "  make                 - same as 'make build' (default)"
	@echo "  make build           - static bin/cdialog (CGO_ENABLED=0)"
	@echo "  make run ARGS='...'  - build and run cdialog with ARGS"
	@echo "  make demo            - interactive demo of all widgets (TTY)"
	@echo "  make test            - go test ./..."
	@echo "  make test-race       - go test -race -count=1 ./..."
	@echo "  make cover           - coverage + $(COVER_HTML)"
	@echo "  make vet             - go vet ./..."
	@echo "  make fmt simplify    - rewrite formatting"
	@echo "  make fmt-check       - fail if gofmt -s is needed"
	@echo "  make screenshots     - regenerate doc/release/images (tmux+soffice)"
	@echo "  make coverage-check  - root coverage >= 90%"
	@echo "  make check           - fmt-check + vet + test + readme-check"
	@echo "  make ci              - check + build + test-race (as in CI)"
	@echo "  make install         - install binary and man page into PREFIX"
	@echo "  make uninstall       - remove installed files"
	@echo "  make clean           - build and coverage artifacts"

all: build

build:
	@mkdir -p $(OUTDIR)
	CGO_ENABLED=0 $(GO) build -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/cdialog
	@ls -lh $(BIN) | awk '{print ">>> $(BIN) size:", $$5}'

run: build
	$(BIN) $(ARGS)

demo: build
	tests/cdialog-demo.sh

test:
	$(GO) test ./...

test-race:
	$(GO) test -race -count=1 ./...

coverage-check:
	@$(GO) test -coverprofile=/tmp/cdialog-cover.out . >/dev/null
	@cov=$$($(GO) tool cover -func=/tmp/cdialog-cover.out | awk '/total:/{print $$3}' | tr -d '%'); \
	rm -f /tmp/cdialog-cover.out; \
	awk -v c="$$cov" 'BEGIN{exit !(c>=90.0)}' || { \
		echo "coverage: $$cov% < 90.0%" >&2; exit 1; }; \
	echo "coverage: $$cov% (>=90.0%)"

cover:
	$(GO) test -coverprofile=$(COVER_FILE) -covermode=atomic ./...
	@$(GO) tool cover -html=$(COVER_FILE) -o $(COVER_HTML)
	@rm -f $(COVER_FILE)
	@echo ">>> coverage: $(COVER_HTML)"

vet:
	$(GO) vet ./...

fmt:
	gofmt -w -s .

simplify:
	gofmt -l -w -s .

fmt-check:
	@out=$$(gofmt -l -s .); \
	if [ -n "$$out" ]; then \
		echo "gofmt -s is needed:" >&2; echo "$$out" >&2; exit 1; \
	fi

check: fmt-check vet test api-check trace-check no-tty docs-check readme-check check-external process-check idea-check code-docrefs

# Реестр внешних модулей (REGULATION §2.10).
check-external:
	@./scripts/check-external.sh

code-docrefs:
	@./scripts/code-docrefs.sh

api-check:
	@bash scripts/api-snapshot.sh

api-write:
	@bash scripts/api-snapshot.sh --write

trace:
	@bash scripts/trace.sh --write

trace-check:
	@bash scripts/trace.sh

no-tty:
	@bash tests/no-tty.sh

docs-check:
	@bash tests/docs.sh
	@bash scripts/make-screenshots.sh --check
	@bash tests/docs-completeness.sh

screenshots:
	@bash scripts/make-screenshots.sh

matrix:
	@bash tests/matrix-dialog.sh

matrix-verbose:
	@bash tests/matrix-dialog.sh --verbose

docs:
	@bash scripts/build-docs.sh --formats txt,odt,pdf --book

# README пакетов из go doc (REGULATION §2.8): README.md — godocmd,
# README.txt — go doc -all. Исключения (рукописный корень) — godocmd.conf.
AI_RND  ?= $(HOME)/work/ai-rnd
GODOCMD ?= $(AI_RND)/bin/godocmd
READMES ?= $(AI_RND)/tools/readme-txt.sh

readme:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@$(GODOCMD) -all -outdir . -links relative
	@bash "$(READMES)" .

readme-check:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@$(GODOCMD) -all -outdir . -links relative -check
	@bash "$(READMES)" --check .

ci: check build test-race

install: build
	install -d $(DESTDIR)$(PREFIX)/bin
	install -m 0755 $(BIN) $(DESTDIR)$(PREFIX)/bin/cdialog
	install -d $(DESTDIR)$(PREFIX)/share/man/man1
	install -m 0644 doc/man/cdialog.1 $(DESTDIR)$(PREFIX)/share/man/man1/cdialog.1
	install -d $(DESTDIR)$(PREFIX)/share/doc/cdialog/licenses
	install -m 0644 README.md doc/SPEC/SPEC.md $(DESTDIR)$(PREFIX)/share/doc/cdialog/
	install -m 0644 doc/CODING-STANDARD.md $(DESTDIR)$(PREFIX)/share/doc/cdialog/
	install -m 0644 doc/licenses/*.txt $(DESTDIR)$(PREFIX)/share/doc/cdialog/licenses/

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/cdialog
	rm -f $(DESTDIR)$(PREFIX)/share/man/man1/cdialog.1
	rm -rf $(DESTDIR)$(PREFIX)/share/doc/cdialog

clean:
	rm -rf $(OUTDIR)
	rm -f $(COVER_FILE) $(COVER_HTML)

MSG ?= chore(auto): автоматические/механические правки

commit-local:
	git add -A
	git commit -m "$(MSG)"

commit: commit-local
	git push

# Справка для первой реплики агента (ai-rnd §5.1): TODO, долг, планы,
# аудиты, ADR; порядок работ — §5.14b.
.PHONY: brief
brief:
	@bash scripts/brief.sh .

# ai-rnd 0.0.2: процессы и гейты (без комплекта — SKIP)
AI_RND ?= $(HOME)/work/ai-rnd
PLAN_SINCE ?= 4

process-check: change-check plan-check decisions evidence-check debt-check debt-selftest changelog-check qa-check idea-check audit-check secdev-check safe-go-scan

safe-go-scan: ## детекторы безопасного Go (research 0018)
	@python3 scripts/safe-go-scan.py --root . --gate --baseline=doc/ai/quality/SAFE-GO-BASELINE.tsv

change-check: ## пакеты изменения SPEC
	@if [ -f "$(AI_RND)/tools/change_check.py" ]; then \
	  python3 "$(AI_RND)/tools/change_check.py" --check --root .; \
	else echo "change-check: SKIP (no ai-rnd)"; fi

plan-check: ## DoR, волны и findings новых планов
	@if [ -f "$(AI_RND)/tools/plan_check.py" ]; then \
	  python3 "$(AI_RND)/tools/plan_check.py" --check --since $(PLAN_SINCE) --root .; \
	else echo "plan-check: SKIP (no ai-rnd)"; fi

decisions: ## очередь решений класса B
	@if [ -f "$(AI_RND)/tools/decision_queue.py" ]; then \
	  python3 "$(AI_RND)/tools/decision_queue.py" --brief --root .; \
	else echo "decisions: SKIP (no ai-rnd)"; fi

evidence-check: ## пакет доказательств и STALE
	@if [ -f "$(AI_RND)/tools/evidence.py" ]; then \
	  python3 "$(AI_RND)/tools/evidence.py" check --root .; \
	else echo "evidence-check: SKIP (no ai-rnd)"; fi

changelog-check: ## CHANGELOG.md: новые записи сверху (CL-01)
	@if [ -f CHANGELOG.md ] && [ -f "$(AI_RND)/tools/check_changelog_order.py" ]; then \
	  python3 "$(AI_RND)/tools/check_changelog_order.py" --check CHANGELOG.md; \
	else echo "changelog-check: SKIP (no CHANGELOG/ai-rnd)"; fi

qa-check: ## протоколы qa/: обязательные поля (QA-01)
	@if [ -d doc/ai/qa ] && [ -f "$(AI_RND)/tools/protocol_check.py" ]; then \
	  python3 "$(AI_RND)/tools/protocol_check.py" --check --root .; \
	else echo "qa-check: SKIP (no qa/ai-rnd)"; fi

idea-check: ## IDEA↔SPEC: принципы, карта, отпечаток PDF
	@if [ -f IDEA.md ]; then \
		if [ -f "$(AI_RND)/tools/idea_check.py" ]; then \
			python3 "$(AI_RND)/tools/idea_check.py" --check --root .; \
		else echo "idea-check: FAIL: нет $(AI_RND)/tools/idea_check.py"; exit 1; fi; \
	else echo "idea-check: SKIP (no root IDEA.md)"; fi

debt-check: ## реестр техдолга: формат, статусы, сводка, красный флаг (SPEC-T)
	@if [ -f "$(AI_RND)/tools/debt_check.py" ]; then \
	  python3 "$(AI_RND)/tools/debt_check.py" --check --root .; \
	else echo "debt-check: FAIL: нет $(AI_RND)/tools/debt_check.py"; exit 1; fi

debt-selftest: ## негативная фикстура гейта техдолга (AC-DEBT-02)
	@bash tests/debt-gate.sh

audit-check: ## процесс внешнего аудита и дефектов (REGULATION §5.16)
	@python3 scripts/audit-check.py

secdev-check: ## требования безопасной разработки (REGULATION §6.9)
	@python3 scripts/secdev-check.py

idea-pdf: ## IDEA.md -> IDEA.pdf (производный артефакт)
	@if [ -f IDEA.md ]; then \
		if [ -f "$(AI_RND)/tools/build_features.py" ]; then \
			python3 "$(AI_RND)/tools/build_features.py" --profile idea \
				--src $(CURDIR)/IDEA.md --out $(CURDIR)/IDEA.pdf; \
		else echo "idea-pdf: FAIL: нет $(AI_RND)/tools/build_features.py"; exit 1; fi; \
	else echo "idea-pdf: SKIP (no root IDEA.md)"; fi
.PHONY: audit
audit: ## отчёт и JSON аудита ai-rnd (SKIP без комплекта)
	@if [ ! -x "$(AI_RND)/tools/ai-rnd-check.sh" ]; then \
	  echo "audit: SKIP — нет $(AI_RND)/tools/ai-rnd-check.sh"; exit 0; fi
	@mkdir -p dist/audit
	@"$(AI_RND)/tools/ai-rnd-check.sh" --report dist/audit/report.md --json . > dist/audit/report.json
	@echo "audit: dist/audit/report.md"
