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
	p := mpb.New(mpb.WithWidth(64))

	name := "Single Bar:"
	// create a single bar, which will inherit container's width
	bar := p.New(total,
		// BarFillerBuilder with custom style
		mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
		mpb.PrependDecorators(
			// display our name with one space on the right
			decor.Name(name, decor.WC{C: decor.DindentRight | decor.DextraSpace}),
			// replace ETA decorator with "done" message, OnComplete event
			decor.OnComplete(decor.AverageETA(decor.ET_STYLE_GO), "done"),
		),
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
