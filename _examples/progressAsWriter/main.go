package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

func main() {
	total, numBars := 100, 2
	var bwg sync.WaitGroup
	bwg.Add(numBars)
	done, exit := make(chan any), make(chan any)
	p := mpb.New(
		mpb.WithWidth(64),
		mpb.WithShutdownNotifier(done),
	)

	log.SetOutput(p)

	// trick to have an empty line gap between bars and logs
	nopBar := p.New(0, nil)
	go func() {
		bwg.Wait()
		log.Println("completing nop bar")
		nopBar.EnableTriggerComplete()
		p.Wait()
	}()

	// log noise goroutine
	go func() {
		defer close(exit)
		for {
			select {
			case <-done:
				// after done any write to *mpb.Progress would return mpb.ErrDone
				// std logger would ignore any errors silently
				// 3rd party loggers may behave differently
				// see https://github.com/vbauerster/mpb/issues/141
				log.Println("this line is never expected to be printed")
				return
			default:
				log.Println("waiting for done")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	for i := range numBars {
		name := fmt.Sprintf("Bar#%d:", i)
		bar := p.AddBar(int64(total),
			mpb.PrependDecorators(
				decor.Name(name),
				decor.Percentage(decor.WCSyncSpace),
			),
			mpb.AppendDecorators(
				decor.OnComplete(
					decor.EwmaETA(decor.ET_STYLE_GO, 30, decor.WCSyncWidth), "done",
				),
			),
		)
		// simulating some work
		go func() {
			defer func() {
				log.Println(name, "done")
				bwg.Done()
			}()
			rng := rand.New(rand.NewSource(time.Now().UnixNano()))
			max := 100 * time.Millisecond
			for range total {
				// start variable is solely for EWMA calculation
				// EWMA's unit of measure is an iteration's duration
				start := time.Now()
				time.Sleep(time.Duration(rng.Intn(10)+1) * max / 10)
				// we need to call EwmaIncrement to fulfill ewma decorator's contract
				bar.EwmaIncrement(time.Since(start))
			}
		}()
	}

	<-exit
}
