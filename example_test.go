package mpb_test

import (
	crand "crypto/rand"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const maxSleep = 100 * time.Millisecond

func Example() {
	var total int64 = 100
	// initialize progress container, with custom width
	p := mpb.New(mpb.WithWidth(64))

	name := "Single Bar:"
	// create a single bar, which will inherit container's width
	bar := p.New(total,
		// BarFillerBuilder with custom style
		mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
		mpb.PrependDecorators(
			// display our name with one space on the right
			decor.Name(name, decor.WC{C: decor.DindentRight | decor.DextraSpace}),
			// replace ETA decorator with "done" message, OnComplete event
			decor.OnComplete(decor.AverageETA(decor.ET_STYLE_GO), "done"),
		),
		mpb.AppendDecorators(decor.Percentage()),
	)
	// simulating some work
	bar.Increment()
	for range total - 1 {
		time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
		bar.Increment()
	}
	// wait for our bar to complete and flush
	p.Wait()
}

func ExampleBar_Completed() {
	p := mpb.New()
	bar := p.AddBar(100)

	for !bar.Completed() {
		time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
		bar.Increment()
	}

	p.Wait()
}

func ExampleBar_ProxyReader() {
	// import crand "crypto/rand"
	var total int64 = 16 * 1024 * 1024
	reader := io.LimitReader(crand.Reader, total)

	p := mpb.New()
	bar := p.AddBar(total,
		mpb.PrependDecorators(
			decor.CountersKibiByte("% .2f / % .2f"),
		),
		mpb.AppendDecorators(
			decor.EwmaETA(decor.ET_STYLE_GO, 30),
		),
	)

	// create proxy reader
	proxyReader, err := bar.ProxyReader(reader)
	if err != nil {
		panic(err)
	}

	// and copy from reader, ignoring errors
	_, err = io.Copy(io.Discard, proxyReader)
	if err != nil {
		panic(err)
	}

	p.Wait()
}

func ExampleBar_ProxyWriter() {
	const source = "some io.Reader stream to be read"
	p := mpb.New()
	bar := p.AddBar(int64(len(source)),
		mpb.PrependDecorators(
			decor.CountersKibiByte("% .2f / % .2f"),
		),
		mpb.AppendDecorators(
			decor.EwmaETA(decor.ET_STYLE_GO, 30),
		),
	)
	var buf strings.Builder
	// create proxy writer
	pw, err := bar.ProxyWriter(&buf)
	if err != nil {
		panic(err)
	}
	type wrapReader struct {
		io.Reader
	}
	// wrapReader is needed to ensure that pw transforms into io.ReaderFrom
	// without wrapReader pw will act as io.Writer only
	_, err = io.Copy(pw, wrapReader{strings.NewReader(source)})
	if err != nil {
		panic(err)
	}

	p.Wait()
	fmt.Println(buf.String())
}
