# cdialog — СПЕЦИФИКАЦИЯ: ИНТЕРФЕЙСЫ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-D-interfaces.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

Ссылки: SPEC.md §2, §3, §5

Контракт: SPEC-contracts.snapshot (генерируется)

## 1. CLI

cdialog [опции] ВИДЖЕТ АРГ; опции/виджеты/аргументы - SPEC §2; --help/-h, --version; коды 0/1/2/3/130/255; результат 0/3 только.

## 2. Go API

Parse(args []string) (*Command, error) Run(c *Command) int Execute(c *Command) (string, int, error) Progress(ctx context.Context, c *Command, ch <-chan int) (int, error) Version; ошибки ErrNoTTY, ErrNotWidget, ErrNilCommand. API без глобального состояния (кроме Version), экран на виджет.

## 3. Ошибки/коды

Разбор - error/код 2; TERM=dumb/нет TTY - ErrNoTTY/255; ошибки виджета - понятное сообщение; секретов в argv/логах нет.

## 4. Совместимость

Поведение dialog(1) в заявленном подмножестве; неизвестные опции пропускаются; изменение контракта - по CR + снимок + тесты.
