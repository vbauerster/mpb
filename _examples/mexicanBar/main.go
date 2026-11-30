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

	name := "Complex Filler:"
	bs := mpb.BarStyle()
	bs = bs.LboundMeta(func(s string) string {
		return "\033[34m" + s + "\033[0m" // blue
	})
	bs = bs.Filler("_").FillerMeta(func(s string) string {
		return "\033[36m" + s + "\033[0m" // cyan
	})
	bs = bs.Tip("⛵").TipMeta(func(s string) string {
		return "\033[31m" + s + "\033[0m" // red
	})
	bs = bs.TipOnComplete() // leave tip on complete
	bs = bs.Padding("_").PaddingMeta(func(s string) string {
		return "\033[36m" + s + "\033[0m" // cyan
	})
	bs = bs.RboundMeta(func(s string) string {
		return "\033[34m" + s + "\033[0m" // blue
	})
	bar := p.New(total, bs,
		mpb.PrependDecorators(decor.Name(name)),
		mpb.AppendDecorators(decor.Percentage()),
	)
	// simulating some work
	for range total {
		time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
		bar.Increment()
	}
	// wait for our bar to complete
	p.Wait()
}
