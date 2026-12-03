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
		repeat     int
		limit      int
		ewma       bool
		wrapReader bool
		wrapProxy  bool
	}{
		{},
		{
			repeat: 1,
		},
		{
			repeat:    1,
			ewma:      true,
			wrapProxy: true,
		},
		{
			repeat:     1,
			ewma:       true,
			wrapProxy:  true,
			wrapReader: true,
		},
		{
			repeat:     1,
			limit:      1,
			wrapReader: true,
		},
		{
			repeat:     1,
			limit:      1,
			ewma:       true,
			wrapReader: true,
		},
		{
			repeat:     1,
			limit:      1,
			ewma:       true,
			wrapProxy:  true,
			wrapReader: true,
		},
		{
			repeat:     1,
			limit:      2,
			wrapReader: true,
		},
		{
			repeat:     1,
			limit:      2,
			ewma:       true,
			wrapReader: true,
		},
		{
			repeat:     1,
			limit:      2,
			ewma:       true,
			wrapProxy:  true,
			wrapReader: true,
		},
		{
			repeat: 100,
		},
		{
			repeat: 100,
			ewma:   true,
		},
		{
			repeat:    100,
			ewma:      true,
			wrapProxy: true,
		},
		{
			repeat:     100,
			wrapReader: true,
		},
		{
			repeat:     100,
			ewma:       true,
			wrapReader: true,
		},
		{
			repeat:     100,
			ewma:       true,
			wrapProxy:  true,
			wrapReader: true,
		},
		{
			repeat:     100,
			limit:      51,
			ewma:       true,
			wrapReader: true,
		},
		{
			repeat:     100,
			limit:      51,
			ewma:       true,
			wrapProxy:  true,
			wrapReader: true,
		},
		{
			repeat:     100,
			limit:      51,
			wrapReader: true,
		},
	}

	p := mpb.New(mpb.WithOutput(io.Discard))
	seen := make(map[string]bool)

	for i, tc := range tests {
		if tc.limit > 0 && !tc.wrapReader {
			t.Fatal("expected wrapReader=true on tc.limit > 0")
		}
		if tc.wrapProxy && !tc.ewma {
			t.Fatal("expected both wrapProxy and ewma to be true")
		}
		name := fmt.Sprintf("%+v", tc)
		if !seen[name] {
			seen[name] = true
		} else {
			t.Fatalf("dup test: %s", name)
		}
		var source string
		if tc.repeat > 0 {
			source = strings.Repeat("s", tc.repeat)
		}
		t.Run(fmt.Sprintf("%d:%s", i, name), func(t *testing.T) {
			var buf strings.Builder
			var r io.Reader
			if tc.wrapReader {
				if tc.limit > 0 {
					r = io.LimitReader(strings.NewReader(source), int64(tc.limit))
				} else {
					r = wrapReader{strings.NewReader(source)}
				}
			} else {
				r = strings.NewReader(source)
			}
			bar := p.New(int64(tc.repeat), mpb.NopStyle(),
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
			r, err := bar.ProxyReader(r)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wrapProxy && tc.ewma {
				r = wrapReader{r}
			}
			_, err = io.Copy(&buf, r)
			if err != nil {
				t.Fatal(err)
			}
			readLen := cmp.Or(min(tc.limit, tc.repeat), tc.repeat)
			if current := bar.Current(); current != int64(readLen) {
				t.Errorf("expected current=%d, got=%d", tc.repeat, current)
			}
			content := source[:readLen]
			if s := buf.String(); s != content {
				t.Error("buf.String() != content")
			}
		})
	}
	p.Wait()
}
