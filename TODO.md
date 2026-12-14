# # TODO — только открытые/текущие задачи. История — git, планы, AGENT-LOG.md.

| Поле | Значение |
|---|---|
| # Формат: [ ]/[~] ID | суть; ссылка. [x] удалять при следующей правке. |
| [ ] CD-0001 | Трассировка: полный охват REQ (сейчас ключевые тесты); ссылка: doc/SPEC/SPEC-H-traceability.txt |
| [ ] CD-0002 | Снимок API как гейт: поддерживать при изменении API; ссылка: doc/ai/quality/DECISIONS.txt D-01 |
| [ ] CD-0003 | Покрытие тестами: поднять root до >=90% (сейчас 85%); план: doc/ai/plans |
| [ ] CD-0004 | Проверить реальный терминал/PTY на Astra/Aurora; протокол, если нельзя автоматизировать |
| [x] CD-0012 | P2: textbox/tailbox(follow)/pause/programbox/progressbox/prgbox — сделано |
| [x] CD-0020 | Закрыто 2026.12.14: buildlist (on/off, фокус, Tab/Enter), матрица 30/30; визуал двух панелей не сверялся — строка в PARITY-MATRIX |

[x] CD-0030 Миграция документов на Markdown (+ журнал) по ai-rnd §4.10 Заведено 2026.12.13 по указанию Автора: doc/SPEC, doc/ai, TODO, CODING-STANDARD, agents/HANDOFF.template - в .md; попутно журнал AGENT-LOG.md -> AGENT-LOG.md. Не трогаем: VERSION.txt, DOCS-INVENTORY, index, COVERAGE-BASELINE, snapshot, doc/licenses. Основание: D-02, ai-rnd REGULATION §4.10, D-13/D-15/D-16. План: doc/ai/plans/0003.plan-md-migration.md. Тесты: make check (fmt-check, vet, test, api-check, trace-check, no-tty, docs-check), make doc.
