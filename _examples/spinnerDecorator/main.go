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
	maxSleep = 100 * time.Millisecond
)

func main() {
	wg := new(sync.WaitGroup)
	p := mpb.New(
		mpb.WithWidth(64),
		mpb.WithWaitGroup(wg), // wg will be waited at p.Wait() call
	)

	for i := range numBars {
		name := fmt.Sprintf("Bar#%d:", i)
		bar := p.AddBar(total,
			mpb.PrependDecorators(
				// simple name decorator
				decor.Name(name),
				decor.OnComplete(
					// spinner decorator with default style
					decor.Spinner(nil, decor.WCSyncSpace), "done",
				),
			),
			mpb.AppendDecorators(
				// decor.DSyncWidth bit enables column width synchronization
				decor.Percentage(decor.WCSyncWidth),
			),
		)
		// simulating some work
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(i+1), uint64(i+2)))
			bar.Increment()
			for range total - 1 {
				time.Sleep(time.Duration(rng.IntN(10)+1) * maxSleep / 10)
				bar.Increment()
			}
		})
	}

	p.Wait()
}
