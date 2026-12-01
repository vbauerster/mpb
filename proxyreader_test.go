package mpb_test

import (
	"cmp"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

func TestBarProxyReader(t *testing.T) {
	type wrapReader struct {
		io.Reader
	}

	tests := []struct {
		source     string
		limit      int
		ewma       bool
		wrapReader bool
	}{
		{
			source: "",
		},
		{
			source: "s",
		},
		{
			source:     "s",
			limit:      1,
			wrapReader: true,
		},
		{
			source:     "s",
			limit:      1,
			ewma:       true,
			wrapReader: true,
		},
		{
			source:     "s",
			limit:      2,
			wrapReader: true,
		},
		{
			source:     "s",
			limit:      2,
			ewma:       true,
			wrapReader: true,
		},
		{
			source: strings.Repeat("s", 100),
		},
		{
			source: strings.Repeat("s", 100),
			ewma:   true,
		},
		{
			source:     strings.Repeat("s", 100),
			wrapReader: true,
		},
		{
			source:     strings.Repeat("s", 100),
			ewma:       true,
			wrapReader: true,
		},
		{
			source:     strings.Repeat("s", 100),
			limit:      55,
			ewma:       true,
			wrapReader: true,
		},
		{
			source:     strings.Repeat("s", 100),
			limit:      55,
			wrapReader: true,
		},
	}

	p := mpb.New(mpb.WithOutput(io.Discard))
	for i, tc := range tests {
		name := fmt.Sprintf("%d:ewma=%t:wrap=%t:limit=%d", i, tc.ewma, tc.wrapReader, tc.limit)
		t.Run(name, func(t *testing.T) {
			var buf strings.Builder
			var r io.Reader
			if tc.wrapReader {
				if tc.limit > 0 {
					r = io.LimitReader(strings.NewReader(tc.source), int64(tc.limit))
				} else {
					r = wrapReader{strings.NewReader(tc.source)}
				}
			} else {
				r = strings.NewReader(tc.source)
			}
			bar := p.New(int64(len(tc.source)), mpb.NopStyle(),
				mpb.AppendDecorators(
					decor.ConditionalLazy(tc.ewma,
						func() decor.Decorator {
							return decor.EwmaETA(decor.ET_STYLE_GO, 30)
						},
						nil,
					),
				),
			)
			defer bar.Abort(false)
			pr, err := bar.ProxyReader(r)
			if err != nil {
				t.Fatal(err)
			}
			_, err = io.Copy(&buf, pr)
			if err != nil {
				t.Fatal(err)
			}
			readLen := cmp.Or(min(tc.limit, len(tc.source)), len(tc.source))
			if current := bar.Current(); current != int64(readLen) {
				t.Errorf("expected current=%d, got=%d", len(tc.source), current)
			}
			content := tc.source[:readLen]
			if s := buf.String(); s != content {
				t.Error("buf.String() != content")
			}
		})
	}
	p.Wait()
}
