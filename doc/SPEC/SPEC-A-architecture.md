# cdialog — СПЕЦИФИКАЦИЯ: АРХИТЕКТУРА

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-A-architecture.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

Ссылки: SPEC.md §1, §5, §6

## 1. Компоненты

```
    cmd/cdialog/     точка входа CLI: разбор, Run, коды возврата;
    корневой пакет  Parse/Command, Execute, Run, Progress, виджеты,
                    раскладка, результат, Version;
    UI-слой          tcell: экран, события, отрисовка рамки/виджетов;
    doc/man          man-страница; tests - unit/PTY/UI.
```

## 2. Зависимости

github.com/gdamore/tcell/v2 (pure Go), вспомогательные модули; CGO не требуется; libdialog/libncurses/system dialog не нужны. Модуль github.com/azorg/cdialog; потребители не копируют пакет.

## 3. Границы

Пакет не использует глобальное состояние (кроме Version); экран создаётся/закрывается на виджет; CLI и библиотека используют один движок. Сеть/сервисы/конфиги вне области.

## 4. Проверки

make build/test/test-race/check; PTY/UI-тесты; go vet/gofmt.
