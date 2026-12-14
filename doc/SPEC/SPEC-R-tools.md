# cdialog — СПЕЦИФИКАЦИЯ: ИНСТРУМЕНТЫ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-R-tools.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

| Утилита | Мин. | Обяз. | Проверка | При отсутствии |
|---|---|---|---|---|
| bash | 4.4 | да | bash --version | FAIL |
| git | 2.30 | да | git --version | FAIL |
| make | 4.3 | да | make --version | FAIL |
| go | 1.27 | да | go version | FAIL |
| gcc | 10 | optional | gcc --version | SKIP (race/cgo не нужен) |
| pandoc | 2 | optional | pandoc --version | SKIP (документы) |
| tmux | 3 | optional | tmux -V | SKIP (матрица/снимки) |
| soffice | 7 | optional | soffice --version | SKIP (PNG/PDF) |
| tcell | - | да (модуль) | go list | FAIL |
| man | - | optional | man --version | SKIP |

Текущая среда - Linux; Windows - WSL/Git Bash как будущая. Сборка: CGO_ENABLED=0; бинарники только в bin/; версия из VERSION.txt.
