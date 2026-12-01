package main

import (
	crand "crypto/rand"
	"io"
	"math/rand/v2"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	size     = 16
	ewmaAge  = 30
	maxSleep = 100 * time.Millisecond
)

func main() {
	p := mpb.New(mpb.WithWidth(60))

	bar := p.New(size*1024*1024,
		mpb.BarStyle().Rbound("|"),
		mpb.PrependDecorators(
			decor.Counters(decor.SizeB1024(0), "% .2f / % .2f"),
		),
		mpb.AppendDecorators(
			decor.EwmaETA(decor.ET_STYLE_GO, ewmaAge),
			decor.Name(" ] "),
			decor.EwmaSpeed(decor.SizeB1024(0), "% .2f", ewmaAge),
		),
	)
	pr := func() io.Reader {
		r, err := bar.ProxyReader(io.LimitReader(crand.Reader, size*1024))
		if err != nil {
			panic(err)
		}
		return r
	}
	for !bar.Completed() {
		// copy from proxyReader, ignoring errors
		_, err := io.Copy(io.Discard, pr())
		if err != nil {
			panic(err)
		}
		sleep := time.Duration(rand.IntN(10)+1) * maxSleep / 10
		bar.EwmaIncrBy(0, sleep)
		time.Sleep(sleep)
	}

	p.Wait()
}
