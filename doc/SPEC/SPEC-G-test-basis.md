# cdialog — СПЕЦИФИКАЦИЯ: БАЗА ТЕСТОВ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-G-test-basis.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

Ссылки: SPEC.md §7; SPEC-H; patterns/testing.md

## 1. Правило

Всё, что можно проверить автоматически, проверяется автоматически; ручной PASS - только для неавтоматизируемого (реальный терминал/ эстетика) с протоколом. «Прокликал» - не доказательство.

## 2. Уровни

L0 fmt/vet/build; L1 unit (args/options/layout/menu/messages/result); L2 UI (tcell simulation) и PTY; L3 race/нагрузка; L4 покрытие; L5 терминалы/железо; L6 дифференциальная матрица dialog 1.3; L7 полнота документации/снимки; L8 приёмка.

## 3. Обязательное

Дефект - регресс (падал ДО/проходит ПОСЛЕ); виджет/опция - unit + сценарий; конкурентность/PTY - -race; негативы/TERM/размеры; совместимость CLI - фикстуры.

## 4. Команды

make check (fmt-check/vet/test/api-check/trace-check); make matrix (dialog+tmux, FAIL при отсутствии); test-race; PTY-тесты на Linux; покрытие/храповик.

## 5. Трассировка

// spec: <ID>; origin: bugs/NNNN; scripts/trace.sh -> doc/ai/index/TRACE.txt; make trace-check.
