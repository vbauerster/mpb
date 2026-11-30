package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	total    = 300
	numBars  = 3
	ewmaAge  = 30
	maxSleep = 100 * time.Millisecond
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	wg := new(sync.WaitGroup)
	p := mpb.NewWithContext(ctx, mpb.WithWaitGroup(wg)) // wg will be waited at p.Wait() call

	for i := range numBars {
		name := fmt.Sprintf("Bar#%02d: ", i)
		bar := p.AddBar(total,
			mpb.PrependDecorators(
				decor.Name(name, decor.WCSyncWidthR),
				decor.EwmaETA(decor.ET_STYLE_GO, ewmaAge, decor.WCSyncWidth),
			),
			mpb.AppendDecorators(
				// note that OnComplete will not be fired, because of cancel
				decor.OnComplete(decor.Percentage(decor.WC{W: 5}), "done"),
			),
		)
		rng := rand.New(rand.NewPCG(uint64(i+1), uint64(i+2)))
		wg.Go(func() {
			for !bar.AbortedOrCompleted() {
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
