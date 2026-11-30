package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/vbauerster/cupwriter"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	numBars  = 4
	ewmaAge  = 30
	maxSleep = 100 * time.Millisecond
)

func main() {
	cw := cupwriter.New(color.Output, false)
	if !cw.IsTerminal() {
		cw.SetTermFd(int(os.Stdout.Fd()))
	}
	// to support color in Windows following both options are required
	p := mpb.New(
		mpb.WithConsoleWriter(cw),
		mpb.WithAutoRefresh(),
	)

	red, green := color.New(color.FgRed), color.New(color.FgGreen)

	for i := range numBars {
		task := fmt.Sprintf("Task#%02d:", i)
		b1 := p.AddBar(max(1, rand.Int64N(10))*11,
			mpb.PrependDecorators(
				decor.Name(task, decor.WC{C: decor.DindentRight | decor.DextraSpace}),
				decor.Name("downloading", decor.WCSyncSpaceR),
				decor.CountersNoUnit("%02d/%02d", decor.WCSyncWidth),
			),
			mpb.AppendDecorators(
				decor.OnComplete(decor.Percentage(decor.WC{W: 5}), "done"),
			),
		)
		go complete(b1)

		// b2 is queued and will run after b1 is done replacing its place
		b2 := p.AddBar(max(1, rand.Int64N(10))*11,
			mpb.BarQueueAfter(b1),
			mpb.BarFillerClearOnComplete(),
			mpb.PrependDecorators(
				decor.Name(task, decor.WC{C: decor.DindentRight | decor.DextraSpace}),
				decor.OnCompleteMeta(
					decor.OnComplete(
						decor.Meta(decor.Name("installing", decor.WCSyncSpaceR), toMetaFunc(red)),
						"done!",
					),
					toMetaFunc(green),
				),
				decor.OnComplete(decor.EwmaETA(decor.ET_STYLE_MMSS, ewmaAge, decor.WCSyncWidth), ""),
			),
			mpb.AppendDecorators(
				decor.OnComplete(decor.Percentage(decor.WC{W: 5}), ""),
			),
		)
		go complete(b2)
	}

	p.Wait()
}

func complete(bar *mpb.Bar) {
	for !bar.Completed() {
		// start variable is solely for EWMA calculation
		// EWMA's unit of measure is an iteration's duration
		start := time.Now()
		time.Sleep(time.Duration((rand.IntN(10) + 1)) * maxSleep / 10)
		// we need to call EwmaIncrement to fulfill ewma decorator's contract
		bar.EwmaIncrement(time.Since(start))
	}
}

func toMetaFunc(c *color.Color) func(string) string {
	return func(s string) string {
		return c.Sprint(s)
	}
}
