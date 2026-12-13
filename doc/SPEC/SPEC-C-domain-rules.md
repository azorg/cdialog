# cdialog — СПЕЦИФИКАЦИЯ: ДОМЕННЫЕ ПРАВИЛА

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-C-domain-rules.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

Ссылки: SPEC.md §2-§4

## 1. CLI

cdialog [опции] ВИДЖЕТ АРГ; неизвестная длинная опция пропускается, неизвестный виджет/неверные аргументы - ошибка (2); --help/--version без TUI.

## 2. Виджеты

menu - один тег; checklist/radiolist - Space, ON/OFF, один в radio; inputbox/password - ввод, Left/Right, insecure; yesno - Yes/No, defaultno; msgbox - прокрутка; infobox - без ожидания; gauge - проценты из stdin, конец/Enter.

## 3. Навигация

Tab/Backtab: поле/список -> кнопки -> снова; Enter на OK/extra возвращает значение/подсветку; Esc отменяет виджет; Ctrl+C - весь сценарий.

## 4. Раскладка

ASCII-рамка, заголовок центрирован; авто-размер по тексту; явный - нижняя граница; длинный текст перенос; индикаторы прокрутки ^/v; кнопки не выходят за рамку; LANG=C/UTF-8.

## 5. Результат/коды

0 OK/Yes, 1 Cancel/No, 3 extra, 130 Ctrl+C, 255 Esc/dumb/no TTY; печать только для 0/3, до Fini; --stdout или stderr.

## 6. Проверки

args/layout/ui/pty/menu/messages/result; негативы/TERM/размеры.
