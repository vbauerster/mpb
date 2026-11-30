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
	p := mpb.New(mpb.WithWaitGroup(wg)) // wg will be waited at p.Wait() call

	for i := range numBars {
		name := fmt.Sprintf("Bar#%d:", i)
		bar := p.AddBar(total,
			mpb.BarID(i),
			mpb.BarOptional(mpb.BarRemoveOnComplete(), i == 0),
			mpb.PrependDecorators(
				decor.Name(name),
			),
			mpb.AppendDecorators(
				decor.Any(func(s decor.Statistics) string {
					return fmt.Sprintf("completed: %v", s.Completed)
				}, decor.WCSyncSpaceR),
				decor.Any(func(s decor.Statistics) string {
					return fmt.Sprintf("aborted: %v", s.Aborted)
				}, decor.WCSyncSpaceR),
				decor.OnComplete(decor.NewPercentage("%d", decor.WCSyncSpace), "done"),
				decor.OnAbort(decor.NewPercentage("%d", decor.WCSyncSpace), "ohno"),
			),
		)
		rng := rand.New(rand.NewPCG(uint64(i+1), uint64(i+2)))
		wg.Go(func() {
			bar.Increment()
			for i := range total - 1 {
				if bar.ID() == 2 && i > 40 {
					bar.Abort(false)
				}
				time.Sleep(time.Duration(rng.IntN(10)+1) * maxSleep / 10)
				bar.Increment()
			}
		})
	}

	p.Wait()
}
