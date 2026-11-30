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
	var total int64 = size * 1024 * 1024

	r, w := io.Pipe()

	go func() {
		for range 1024 {
			_, err := io.CopyN(w, crand.Reader, size*1024)
			if err != nil {
				panic(err)
			}
			time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
		}
		_ = w.Close()
	}()

	p := mpb.New(mpb.WithWidth(60))

	bar := p.New(total,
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

	// create proxy reader
	proxyReader, err := bar.ProxyReader(r)
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = proxyReader.Close()
	}()

	// copy from proxyReader, ignoring errors
	_, err = io.Copy(io.Discard, proxyReader)
	if err != nil {
		panic(err)
	}

	p.Wait()
}
