# cdialog — СПЕЦИФИКАЦИЯ: ДАННЫЕ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-B-data-model.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (пилот ai-rnd) | Статус: действует |

Ссылки: SPEC.md §2, §4, §5

## 1. Command

Виджет (menu/checklist/radiolist/inputbox/passwordbox/yesno/msgbox/ infobox/gauge/form/mixedform/passwordform), текст, размеры (высота/ширина/высота списка), пункты (тег/описание/ON-OFF), начальное значение, опции (title/backtitle/ stdout/default-item/ok/cancel/extra/separate/insecure/clear).

## 2. Состояние

Экран tcell, текущий виджет, фокус (поле/список/кнопки), позиция списка, ввод, результат, код возврата; на виджет - свой экран, закрывается после завершения (без глобального состояния).

## 3. Результат

Строка/теги; stdout или stderr; --separate-output - по тегу в строке; печать до Fini, чтобы не было лишнего CR; коды 0/1/3/130/255.

## 4. Инварианты

B1. Размер 0 - авто; явный - нижняя граница, текст переносится. B2. Кнопки/рамка не выходят за экран; UTF-8/кириллица не рвутся. B3. Ошибки разбора - код 2; TERM=dumb/нет TTY - 255. B4. Ctrl+C - 130, Esc - 255; инфобокс - 0 сразу.

## 5. Проверки

args/layout/ui/pty/result/menu/messages тесты; SPEC-G.
