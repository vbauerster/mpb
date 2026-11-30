package main

import (
	"fmt"
	"io"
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
	p := mpb.New()

	bar := p.New(total,
		mpb.NopStyle(), // make main bar style nop, so there are just decorators
		mpb.BarBtmExtender(nlMiddleware(mpb.BarStyle().Build())), // extend with normal bar on the next line
		mpb.PrependDecorators(
			decor.Name("Percentage: "),
			decor.NewPercentage("%d"),
		),
		mpb.AppendDecorators(
			decor.Name("ETA: "),
			decor.OnComplete(
				decor.AverageETA(decor.ET_STYLE_GO), "done",
			),
		),
	)
	// simulating some work
	for range total {
		bar.Increment()
		time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
	}
	// wait for our bar to complete and flush
	p.Wait()
}

func nlMiddleware(base mpb.BarFiller) mpb.BarFiller {
	return mpb.BarFillerFunc(func(w io.Writer, st decor.Statistics) error {
		err := base.Fill(w, st)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w)
		return err
	})
}
