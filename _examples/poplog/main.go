package main

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	total    = 100
	numBars  = 4
	ewmaAge  = 30
	maxSleep = 100 * time.Millisecond
)

func main() {
	p := mpb.New(mpb.PopCompletedMode())
	for i := range numBars {
		name := fmt.Sprintf("Bar#%d:", i)
		bar := p.AddBar(total,
			mpb.BarFillerOnComplete(fmt.Sprintf("%s has been completed", name)),
			mpb.BarFillerTrim(),
			mpb.PrependDecorators(
				decor.OnComplete(decor.Name(name), ""),
				decor.OnComplete(decor.NewPercentage(" % d "), ""),
			),
			mpb.AppendDecorators(
				decor.OnComplete(decor.Name(" "), ""),
				decor.OnComplete(decor.EwmaETA(decor.ET_STYLE_GO, ewmaAge), ""),
			),
		)
		// simulating some work
		for range total {
			// start variable is solely for EWMA calculation
			// EWMA's unit of measure is an iteration's duration
			start := time.Now()
			time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
			// we need to call EwmaIncrement to fulfill ewma decorator's contract
			bar.EwmaIncrement(time.Since(start))
		}
	}

	p.Wait()
}
