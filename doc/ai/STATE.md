# cdialog — СОСТОЯНИЕ РАЗРАБОТКИ

==============================================================================

Дата: 2026.12.14 Версия: 0.2.0 Фаза: 1 - функциональный паритет с dialog 1.3.
Фаза 2 (переход проектов-потребителей на модуль) - не начата.

---

## СДЕЛАНО

 - Модуль github.com/azorg/cdialog - функциональная Go-альтернатива
   dialog(1) 1.3: все виджеты (формы/диалоги) и все общие опции/флаги.

 - Корневой пакет cdialog: args.go (разбор всех опций/цепочек),
   cdialog.go (Run/Execute/dispatch/спецрежимы), ui.go (списки, меню,
   ввод, сообщения, gauge), form.go, boxes.go, misc.go, extra.go
   (fselect/dselect, editbox, inputmenu, buildlist, treeview),
   text.go (пробелы, \Z-цвета, strftime, кавычки), trace.go,
   fd_unix.go/fd_other.go; cmd/cdialog/main.go.

 - Виджеты: menu, checklist, radiolist, inputmenu, buildlist, treeview,
   inputbox, passwordbox, form, mixedform, passwordform, textbox,
   editbox, tailbox, tailboxbg, fselect, dselect, calendar, timebox,
   rangebox, pause, gauge, mixedgauge, programbox, progressbox, prgbox,
   yesno, msgbox, infobox.

 - Опции: полный набор dialog 1.3 и совместимые синонимы; цепочки
   --and-widget; --file/--args/--; вывод через stdout/stderr/output-fd;
   separators/quoted/single-quoted; help/extra/default-button; help-status/
   help-tags/item-help; whitespace/colors/tab; timeout/sleep/last-key;
   print-*/create-rc/trace; переменные DIALOGOPTS/DIALOG_*/DIALOG_TTY.

 - Документация: README.md (полные таблицы), man-страница cdialog(1)
   (все опции, виджеты, форматы, коды, окружение, примеры),
   doc/release/cdialog.md (полное руководство, 1084 строки, 29 снимков
   диалогов), doc/SPEC/SPEC.md (функциональный паритет), PARITY-MATRIX.md.
   Аудит полноты - doc/ai/audit/0001.docs-completeness.md.

 - Проверки: unit/UI/PTY-тесты, дифференциальная матрица
   tests/matrix-dialog.sh против установленного dialog 1.3 (66 сценариев).

---

## ПРОВЕРКИ

```
  make check                        PASS
  go test ./...                     PASS
  go test -race -count=1 ./...      PASS
  go vet ./...                      PASS
  gofmt -l -s .                     пусто
  make matrix                       66/66 PASS (dialog 1.3 + tmux)
  make docs                         24 стр. A4 PDF, 29 images
  make docs-check                   полнота: 29 виджетов/29 images
  make coverage-check               90.0% (>=90.0%)
  make trace-check                  trace-coverage: OK (40 ids)
  CGO_ENABLED=0 go build ./...      PASS
  make ci                           прогнать после правок
```

---

## ОТКРЫТО

```
  CD-0001  Фаза 2: проекты-потребители перевести на модуль: удалить
           локальные internal/cdialog и cmd/cdialog, заменить импорты на
           github.com/azorg/cdialog.
  CD-0002  Фаза 2: перевести сборку инсталляторов потребителей на модуль
           (go.mod + ldflags), проверить bin/cdialog --version.
  CD-0003  Фаза 2: прогнать сценарные тесты TUI/инсталляторов
           потребителей; убедиться, что поведение не изменилось.
```

---

Техдолг: открытого нет (`doc/ai/audit/0002.tech-debt-closure.md`);
TD-006 (Astra/Aurora) принят по протоколу
`doc/ai/quality/TERMINAL-PROTOCOL.md`.

## РИСКИ

 - До фазы 2 у потребителей остаются локальные копии; новые исправления
   cdialog вносить только в этот репозиторий.

 - PTY-тесты зависят от окружения (TERM, /dev/ptmx); в CI проверяются
   на Linux.

 - Матрица требует установленных dialog 1.3 и tmux; при их отсутствии
   это FAIL, а не молчаливый SKIP.

 - Версия потребителя и версия модуля могут различаться; способ
   подстановки - решение Автора (SPEC 8.2).

## Миграция ai-rnd 0007 (2026-12-15)

- Процесс: `doc/ai/PROCESS-0.0.2.md` §8; план `0005`.
- Практики 0007 по свойству; терминология — `doc/ai/GLOSSARY.md`/FAQ.
- Код и контракты не менялись; старые записи сохранены.

## Миграция ai-rnd §5.16 (2026-12-18)

- Процесс внешнего аудита, первопричины, явный upstream-ответ:
  `doc/ai/PROCESS-0.0.2.md` §9; план `0006`.
- Шаблоны: `templates/external-audit.md`,
  `templates/external-audit-report.md`, `templates/bug.md`; гейт
  `make audit-check`; SPEC `REQ-DEF-001`, `REQ-AUD-003..006`.
- Внешний аудит не ведётся; старые записи не переписаны.

## Миграция ai-rnd §5.7: техдолг (2026-12-18)

- План `0007`; `doc/SPEC/SPEC-T-debt.md` (REQ-DEBT-001..008),
  `templates/debt.md`, реестр `doc/ai/debt/TECH-DEBT.md` (канонические
  TD-001..006, сводка генерируется), гейт `make debt-check` и
  `tests/debt-gate.sh`, `make brief` показывает очередь и флаг.
- TD-006 подтверждён решением D-05; активного долга нет, красный флаг
  НЕТ; старые записи не переписаны.

## Миграция ai-rnd §6.9: безопасная разработка (2026-12-18)

- План `0008`; `SPEC-F-security.md`, `SPEC-J-external-norms.md`,
  `SPEC-U-normative-refs.md`, `REQ-SDL-001..005` (SPEC §10), чек-лист
  `checklists/secure-development.md`, `templates/bug.md` §0;
- внутренний аудит всех ошибок:
  `doc/ai/audit/2026-12-internal-audit-all-errors.md` (баги 0001, 0002);
- гейт `make secdev-check` (в `process-check`), тесты
  `secdev_process_test.go`; код и контракты не менялись.

## 2026-12-19: внедрение research 0018 (безопасная разработка Go)

- Внесены safety/security, Go-профиль, class-sweep/валидация,
  RG-01/RG-02 и контрольный проход классификации в
`doc/SPEC/SPEC-F-security.md` и
  `checklists/secure-development.md`; обновлён шаблон бага.
- Добавлены скилы `.agents/skills/safe-go/SKILL.md` и
  `.agents/skills/security-audit/SKILL.md`.
- Код и контракты не менялись; гейты — см. журнал.

## 2026-12-19: волна 1 плана 0009 — safe-go-scan

- Добавлен `scripts/safe-go-scan.py` (D-001/004/006/008/010/012/014/
  020/022/024), цель `make safe-go-scan` в `process-check`, храповик
  `doc/ai/quality/SAFE-GO-BASELINE.tsv` (снимок ошибок; рост запрещён).
- Код и контракты не менялись; гейты — см. журнал.

## 2026-12-19: остатки 0018 закрыты

- `SAFE-GO-BASELINE.tsv`: 0 ошибок (baseline снижен до нуля).
- `safe-go-scan`: 0 errors; D-011/D-018 добавлены; D-001/D-006/
  D-014/D-020/D-022 уточнены; `make safe-go-scan` PASS.
