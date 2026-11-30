package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"time"

	"github.com/pkg/profile"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	totalBars = 42
	ewmaAge   = 30
	maxSleep  = 100 * time.Millisecond
)

var proftype = flag.String("prof", "", "profile type (cpu, mem)")

func main() {
	flag.Parse()
	switch *proftype {
	case "cpu":
		defer profile.Start(profile.CPUProfile, profile.ProfilePath("."), profile.NoShutdownHook).Stop()
	case "mem":
		defer profile.Start(profile.MemProfile, profile.ProfilePath("."), profile.NoShutdownHook).Stop()
	}
	wg := new(sync.WaitGroup)
	p := mpb.New(
		mpb.WithDebugOutput(os.Stderr),
		mpb.WithQueueLen(totalBars), // totalBars is known ahead of time so overriding default queue len is good idea
		mpb.WithWaitGroup(wg),       // wg will be waited at p.Wait() call
	)

	for i := range totalBars {
		name := fmt.Sprintf("Bar#%02d: ", i)
		bar := p.AddBar(max(1, rand.Int64N(10))*11,
			mpb.PrependDecorators(
				decor.Name(name, decor.WCSyncWidthR),
				decor.OnComplete(decor.Percentage(decor.WCSyncWidth), "done"),
			),
			mpb.AppendDecorators(
				decor.OnComplete(decor.EwmaETA(decor.ET_STYLE_GO, ewmaAge, decor.WCSyncWidth), ""),
				decor.EwmaSpeed(decor.SizeB1024(0), "", ewmaAge, decor.WCSyncSpace),
			),
		)
		rng := rand.New(rand.NewPCG(uint64(i+1), uint64(i+2)))
		wg.Go(func() {
			for !bar.Completed() {
				start := time.Now()
				time.Sleep(time.Duration(rng.IntN(10)+1) * maxSleep / 10)
				bar.EwmaIncrement(time.Since(start))
			}
		})
	}

	p.Wait()
}
