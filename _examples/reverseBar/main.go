package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	total    = 100
	numBars  = 3
	ewmaAge  = 30
	maxSleep = 100 * time.Millisecond
)

func main() {
	wg := new(sync.WaitGroup)
	p := mpb.New(mpb.WithWaitGroup(wg)) // wg will be waited at p.Wait() call

	barBuilder := mpb.BarStyle()
	condFillerBuilder := func(cond bool) mpb.BarStyleComposer {
		if cond { // reverse Bar on cond
			return barBuilder.Tip("<").Reverse()
		}
		return barBuilder
	}

	for i := range numBars {
		name := fmt.Sprintf("Bar#%d:", i)
		bar := p.New(total,
			condFillerBuilder(i == 1),
			mpb.PrependDecorators(
				// simple name decorator
				decor.Name(name),
				// decor.DSyncWidth bit enables column width synchronization
				decor.Percentage(decor.WCSyncSpace),
			),
			mpb.AppendDecorators(
				// replace ETA decorator with "done" message, OnComplete event
				decor.OnComplete(
					decor.EwmaETA(decor.ET_STYLE_GO, ewmaAge), "done",
				),
			),
		)
		// simulating some work
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(i+1), uint64(i+2)))
			for range total {
				// start variable is solely for EWMA calculation
				// EWMA's unit of measure is an iteration's duration
				start := time.Now()
				time.Sleep(time.Duration(rng.IntN(10)+1) * maxSleep / 10)
				// we need to call EwmaIncrement to fulfill ewma decorator's contract
				bar.EwmaIncrement(time.Since(start))
			}
		})
	}

	p.Wait()
}
