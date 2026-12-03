package mpb_test

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const content = `Lorem ipsum dolor sit amet, consectetur adipisicing elit, sed do
		eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim
		veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea
		commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit
		esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat
		cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id
		est laborum.`

func TestBarProxyWriter(t *testing.T) {
	type wrapWriter struct {
		io.Writer
	}
	type wrapReader struct {
		io.Reader
	}

	tests := []struct {
		ewma       bool
		wrapDummy  bool
		wrapMulti  bool
		wrapReader bool
	}{
		{},
		{
			wrapDummy: true,
		},
		{
			wrapMulti: true,
		},
		{
			wrapReader: true,
		},
		{
			wrapReader: true,
			wrapDummy:  true,
		},
		{
			wrapReader: true,
			wrapMulti:  true,
		},
		{
			ewma: true,
		},
		{
			ewma:      true,
			wrapDummy: true,
		},
		{
			ewma:      true,
			wrapMulti: true,
		},
		{
			ewma:       true,
			wrapReader: true,
		},
		{
			ewma:       true,
			wrapReader: true,
			wrapDummy:  true,
		},
		{
			ewma:       true,
			wrapReader: true,
			wrapMulti:  true,
		},
	}

	p := mpb.New(mpb.WithOutput(io.Discard))
	seen := make(map[string]bool)

	for i, tc := range tests {
		if tc.wrapDummy && tc.wrapMulti {
			t.Fatal("expected either wrapDummy or wrapMulti")
		}
		name := fmt.Sprintf("%+v", tc)
		if !seen[name] {
			seen[name] = true
		} else {
			t.Fatalf("dup test: %s", name)
		}
		t.Run(fmt.Sprintf("%d:%s", i, name), func(t *testing.T) {
			bar := p.New(int64(len(content)), mpb.NopStyle(),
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
			var buf strings.Builder
			var w io.Writer
			switch {
			case tc.wrapMulti:
				pw, err := bar.ProxyWriter(io.Discard)
				if err != nil {
					t.Fatal(err)
				}
				w = io.MultiWriter(&buf, pw)
			case tc.wrapDummy:
				pw, err := bar.ProxyWriter(&buf)
				if err != nil {
					t.Fatal(err)
				}
				w = wrapWriter{pw}
			default:
				pw, err := bar.ProxyWriter(&buf)
				if err != nil {
					t.Fatal(err)
				}
				w = pw
			}
			var r io.Reader
			if tc.wrapReader {
				// io.Copy checks src.(WriterTo) first so make sure src is just a Reader
				r = wrapReader{strings.NewReader(content)}
			} else {
				r = strings.NewReader(content)
			}
			_, err := io.Copy(w, r)
			if err != nil {
				t.Fatal(err)
			}
			if !bar.Completed() {
				t.Error("expected completed bar:", bar.Current())
			}
			if current := bar.Current(); current != int64(len(content)) {
				t.Errorf("expected current=%d, got=%d", int64(len(content)), current)
			}
			if s := buf.String(); s != content {
				t.Error("buf.String() != content")
			}
		})
	}
	p.Wait()
}
