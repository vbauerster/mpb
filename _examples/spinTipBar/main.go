package main

import (
	"math/rand/v2"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	total    = 100
	maxSleep = 100 * time.Millisecond
)

func main() {
	// initialize progress container, with custom width
	p := mpb.New(mpb.WithWidth(80))

	name := "Single Bar:"
	bar := p.New(total,
		mpb.BarStyle().Tip(`-`, `\`, `|`, `/`).TipMeta(func(s string) string {
			return "\033[31m" + s + "\033[0m" // red
		}),
		mpb.PrependDecorators(decor.Name(name)),
		mpb.AppendDecorators(decor.Percentage()),
	)
	// simulating some work
	bar.Increment()
	for range total - 1 {
		time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
		bar.Increment()
	}
	// wait for our bar to complete and flush
	p.Wait()
}
