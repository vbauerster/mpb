package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"sync/atomic"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	numTasks = 4
	maxSleep = 100 * time.Millisecond
)

var curTask, doneTasks atomic.Uint32

type task struct {
	id    uint32
	total int64
	bar   *mpb.Bar
}

func main() {
	var tasks []*task
	for i := range numTasks {
		task := &task{
			id:    uint32(i + 1),
			total: max(1, rand.Int64N(10)) * 11,
		}
		tasks = append(tasks, task)
	}

	p := mpb.New()
	fillers := toBarFillers(tasks)

	optional := func(i int) mpb.BarOption {
		if i > 0 {
			return mpb.BarQueueAfter(tasks[i-1].bar)
		}
		return nil
	}

	for i := range numTasks {
		tasks[i].bar = p.AddBar(tasks[i].total,
			optional(i),
			mpb.BarTopExtender(fillers...),
			mpb.PrependDecorators(
				decor.Name("current:", decor.WCSyncWidthR),
			),
			mpb.AppendDecorators(
				decor.Percentage(decor.WCSyncWidth),
			),
		)
	}

	tb := p.AddBar(numTasks,
		mpb.PrependDecorators(
			decor.Any(func(st decor.Statistics) string {
				return fmt.Sprintf("TOTAL(%d/%d)", doneTasks.Load(), len(tasks))
			}, decor.WCSyncWidthR),
		),
		mpb.AppendDecorators(
			decor.Percentage(decor.WCSyncWidth),
		),
	)

	for _, t := range tasks {
		curTask.Store(t.id)
		t.bar.Increment()
		for range t.total - 1 {
			time.Sleep(time.Duration(rand.IntN(10)+1) * maxSleep / 10)
			t.bar.Increment()
		}
		doneTasks.Add(1)
		tb.IncrBy(1)
		t.bar.Wait()
	}

	p.Wait()
}

func toBarFillers(tasks []*task) []mpb.BarFiller {
	var fillers []mpb.BarFiller
	filler := func(w io.Writer, st decor.Statistics) (err error) {
		_, err = fmt.Fprintln(w)
		return
	}
	fillers = append(fillers, mpb.BarFillerFunc(filler))
	for _, task := range slices.Backward(tasks) {
		if task == nil {
			continue
		}
		var done bool
		filler = func(w io.Writer, st decor.Statistics) (err error) {
			if task.id == curTask.Load() {
				if !st.Completed {
					_, err = fmt.Fprintf(w, "=> Taksk %02d\n", task.id)
					return
				}
				done = true
			}
			if done {
				_, err = fmt.Fprintf(w, "   Taksk %02d: Done!\n", task.id)
				return
			}
			_, err = fmt.Fprintf(w, "   Taksk %02d\n", task.id)
			return
		}
		fillers = append(fillers, mpb.BarFillerFunc(filler))
	}
	return fillers
}
