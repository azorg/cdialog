# cdialog — СОСТОЯНИЕ РАЗРАБОТКИ

==============================================================================

Дата: 2026.12.03 Версия: 0.1.0 Фаза: 1 - самостоятельный репозиторий создан, проверки зелёные. Фаза 2 (переход проектов-потребителей на модуль) - не начата.

---

## СДЕЛАНО

 - Создан модуль github.com/azorg/cdialog - простая Go-альтернатива
dialog(1).

 - Корневой пакет cdialog: args.go, cdialog.go, ui.go, progress.go,
doc.go; cmd/cdialog/main.go.

 - Виджеты: menu, checklist, radiolist, inputbox, passwordbox, yesno,
msgbox, infobox, gauge, form/mixedform/passwordform; API Execute/Progress.

 - Документация: README.md, doc/SPEC/SPEC.md, AGENTS.md,
doc/CODING-STANDARD.md, doc/ai/*, man-страница.

 - Сборка: Makefile (статический bin/cdialog, версия из VERSION.txt),
CI GitHub Actions, .gitignore.

 - Лицензии сторонних компонентов - doc/licenses/.

---

## ПРОВЕРКИ

```
  go test ./...                     PASS
  go test -race -count=1 ./...      PASS
  go vet ./...                      PASS
  gofmt -l -s .                     пусто
  CGO_ENABLED=0 go build ./cmd/cdialog  PASS, статический бинарник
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
  CD-0004  Релиз 0.0.2: сделан (тег v0.0.2); текущая — 0.0.3 (P1 формы).
  CD-0010  Паритет dialog: P0/P1 (матрица/формы) сделаны; P2-P5 — план 0002.
```

---

## РИСКИ

 - До фазы 2 у потребителей остаются локальные копии; новые исправления
cdialog вносить только в этот репозиторий.

 - PTY-тесты зависят от окружения (TERM, /dev/ptmx); в CI проверяются
на Linux.

 - Версия потребителя и версия модуля могут различаться; способ
подстановки - решение Автора (SPEC 8.2).
