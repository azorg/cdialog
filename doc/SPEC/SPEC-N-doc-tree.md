# cdialog — СПЕЦИФИКАЦИЯ: ДЕРЕВО ДОКУМЕНТОВ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-N-doc-tree.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

## 1. Канон

```
    doc/SPEC/SPEC.md      нормативное ядро
    IDEA.md/IDEA.pdf      замысел (информативный живой артефакт, корень;
                          PDF производный, make idea-pdf/idea-check)
    doc/SPEC/SPEC-A..U     приложения (A-G, H, I, J, N, O, R, S, U;
                           F безопасность, J внешние нормы, U ссылки)
    doc/SPEC/SPEC-T-debt.md управление техническим долгом (приложение T)
    doc/SPEC/README.md    индекс/правила
```

## 2. Рабочие

doc/ai/{plans,bugs,audit,debt,quality,index,STATE.txt}; templates/ (protocol, load-report, bug, external-audit, external-audit-report, debt); checklists/ (secure-development.md); AGENT-LOG.md; AGENTS.md; doc/CODING-STANDARD.md; README.md; VERSION.txt.

## 3. Эксплуатация и руководство

doc/man/cdialog.1; doc/release/cdialog.md (полное руководство);
doc/release/images/ (снимки каждого виджета, генерируются
`scripts/make-screenshots.sh`); tests/.

## 4. Статусы

действует/черновик/в работе/выполнено/отклонено/DEPRECATED. История не сокращается; генерируемое не правится.
