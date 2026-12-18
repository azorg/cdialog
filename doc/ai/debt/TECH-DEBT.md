# cdialog — РЕЕСТР ТЕХНИЧЕСКОГО ДОЛГА

| Поле | Значение |
|---|---|
| Файл | `doc/ai/debt/TECH-DEBT.md` |
| Дата | 2026-12-18 |
| Владелец | Автор проекта |
| Норматив | `doc/SPEC/SPEC-T-debt.md` |
| Статус | действует |

Реестр — единственный источник состояния долга. Правила —
`doc/SPEC/SPEC-T-debt.md` (`REQ-DEBT-001..008`), указатель —
`doc/ai/debt/README.md`. Запись `TD-NNN` не удаляется, ID не
переиспользуется. Сводка ниже генерируется
`python3 $AI_RND/tools/debt_check.py --update --root .` (гейт
`make debt-check`) и руками не правится. Очередь возврата — FIFO внутри
приоритета (P1 -> P4, затем ID); красный флаг — стоп новой разработки.

## Сводка (генерируется; не править вручную)

<!-- DEBT-SUMMARY:BEGIN -->
Активный долг: 0 (ОТКРЫТ 0, В РАБОТЕ 0, ЗАБЛОКИРОВАН 0)
Не активный: 6 (ПРИНЯТ 1, ПЕРЕДАНО 0, ЗАКРЫТ 5, ОТМЕНЁН 0)
Очередь возврата (FIFO): нет
Красный флаг: НЕТ
<!-- DEBT-SUMMARY:END -->

## Реестр

### TD-001
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Трассировка покрывала ключевые тесты, не все ID
- Пакеты: scripts/trace.sh, doc/ai/index
- Источник: аудит 2026-12-12, TD-001
- Доказательство: Теги // spec:, scripts/trace.sh, TRACE.txt; trace-check + trace-coverage (40/40 ID)
- Ссылки: scripts/trace.sh; doc/ai/index/TRACE.txt; make trace-check

### TD-002
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Нет снимка API
- Пакеты: scripts/api-snapshot.sh, doc/SPEC
- Источник: аудит 2026-12-12, TD-002
- Доказательство: SPEC-contracts.snapshot + scripts/api-snapshot.sh; make api-check в check (D-01)
- Ссылки: scripts/api-snapshot.sh; doc/SPEC/SPEC-contracts.snapshot

### TD-003
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Релизные TXT/PDF не собирались; руководство на 1 страницу
- Пакеты: scripts/build-docs.sh, doc/release
- Источник: аудит 0001, TD-003
- Доказательство: scripts/build-docs.sh + doc/release/cdialog.md (1084 строки), 29 снимков, A4/PDF, docs-check
- Ссылки: doc/ai/audit/0001.docs-completeness.md; scripts/build-docs.sh

### TD-004
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: IDEA/приложения/реестры отсутствовали
- Пакеты: IDEA.md, doc/SPEC, doc/ai
- Источник: аудит 2026-12-12, TD-004
- Доказательство: Добавлены IDEA.md/IDEA.pdf, приложения SPEC, реестры doc/ai и SPEC-T
- Ссылки: IDEA.md; doc/SPEC/SPEC-N-doc-tree.md; doc/ai/STATE.md

### TD-005
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Покрытие тестами root 85% (<90%)
- Пакеты: tests, Makefile
- Источник: аудит 0001, TD-005
- Доказательство: Тесты поведения/веток, make coverage-check (90.0%, гейт в CI)
- Ссылки: doc/ai/audit/0002.tech-debt-closure.md; make coverage-check

### TD-006
- Приоритет: P3
- Статус: ПРИНЯТ 2026-12-14
- Тема: PTY только на Linux; Astra/Aurora не проверены
- Пакеты: tests, doc/ai/quality/TERMINAL-PROTOCOL.md
- Источник: аудит 0001, TD-006
- Решение: doc/ai/quality/DECISIONS.md, D-05 (протокол TERMINAL-PROTOCOL)
- Пересмотр: 2027-06-30
- Ссылки: doc/ai/quality/TERMINAL-PROTOCOL.md; doc/ai/quality/DECISIONS.md

## Журнал изменений состояний (append-only)

2026-12-18: реестр переведён на канонический формат `### TD-NNN`
(SPEC-T-debt.md, REQ-DEBT-001..008); TD-006 подтверждён решением D-05;
сводка генерируется debt_check.py; старые записи не переписываются.
