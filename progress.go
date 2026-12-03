// File: "progress.go"

package cdialog

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Progress показывает --gauge, управляемый каналом обновлений.
//
// Контракт канала: каждое число - процент 0..100; закрытие канала
// означает штатное завершение. Отмена ctx, Esc и Ctrl+C прерывают
// показ и возвращают 130/255 по общим правилам cdialog.
//
// Функция нужна TUI-приложению: долгая операция (майнинг, cdrop)
// выполняется в горутине и присылает прогресс, а cdialog остаётся
// единственным экранным движком.
func Progress(ctx context.Context, c *Command, updates <-chan int) (
	code int, err error) {

	if c == nil {
		return 255, ErrNilCommand
	}
	if updates == nil {
		return 0, nil
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		return 255, ErrNoTTY
	}
	s, err := tcell.NewScreen()
	if err != nil {
		return 255, err
	}
	if err = s.Init(); err != nil {
		return 255, err
	}
	code = progressOn(ctx, c, s, updates)
	s.Fini()
	return code, nil
}

// progressOn выполняет шкалу на уже инициализированном экране.
// Используется тестами с tcell.SimulationScreen.
func progressOn(ctx context.Context, c *Command, s tcell.Screen,
	updates <-chan int) int {

	u := &ui{s: s}
	return u.gaugeChannel(ctx, c, updates)
}

// gaugeChannel запускает источник обновлений и общий цикл шкалы.
func (u *ui) gaugeChannel(ctx context.Context, c *Command,
	updates <-chan int) int {

	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case n, ok := <-updates:
				if !ok {
					_ = u.s.PostEvent(gaugeEvent{
						when: time.Now(), done: true})
					return
				}
				_ = u.s.PostEvent(gaugeEvent{
					when: time.Now(), pct: clampPercent(n)})
			case <-ctx.Done():
				_ = u.s.PostEvent(gaugeEvent{
					when: time.Now(), done: true,
					code: CodeInterrupt})
				return
			}
		}
	}()

	code := u.gaugeLoop(c, clampPercent(c.Gauge))
	cancel()
	<-done
	return code
}

// EOF: "progress.go"
