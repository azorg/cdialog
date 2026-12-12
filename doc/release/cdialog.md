# cdialog {{VERSION}}

Краткое руководство: CLI, виджеты, коды возврата. Полная спецификация -
`doc/SPEC/SPEC.txt`, man - `doc/man/cdialog.1`.

## Установка

```bash
make build
```

## Пример

```bash
cdialog --title "Выбор" --menu "Файл" 0 0 0 \
  one "Первый" two "Второй"
```

## Коды

`0` OK/Yes, `1` Cancel/No, `3` extra, `130` Ctrl+C, `255` Esc/TTY.
