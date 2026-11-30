package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

const (
	total    = 100
	numBars  = 3
	maxSleep = 100 * time.Millisecond
)

func main() {
	p := mpb.New()
	err := new(errorWrapper)
	timer := time.AfterFunc(2*time.Second, func() {
		err.set(errors.New("timeout"), rand.IntN(numBars))
	})
	defer timer.Stop()

	for i := range numBars {
		msgCh := make(chan string, 1)
		bar := p.AddBar(total,
			mpb.PrependDecorators(newTitleDecorator(fmt.Sprintf("Bar#%d:", i), msgCh, 16)),
			mpb.AppendDecorators(decor.Percentage(decor.WCSyncWidth)),
		)
		// simulating some work
		rng := rand.New(rand.NewPCG(uint64(i+1), uint64(i+2)))
		barID := i
		go func() {
			for i := 0; i < total; i++ {
				if err.check(barID) {
					msgCh <- fmt.Sprintf("%s at %d, retrying...", err.Error(), i)
					err.reset()
					i--
					bar.SetRefill(int64(i))
					continue
				}
				time.Sleep(time.Duration(rng.IntN(10)+1) * maxSleep / 10)
				bar.Increment()
			}
		}()
	}

	p.Wait()
}

type errorWrapper struct {
	sync.RWMutex
	err   error
	barID int
}

func (ew *errorWrapper) Error() string {
	ew.RLock()
	defer ew.RUnlock()
	return ew.err.Error()
}

func (ew *errorWrapper) check(barID int) bool {
	ew.RLock()
	defer ew.RUnlock()
	return ew.err != nil && ew.barID == barID
}

func (ew *errorWrapper) set(err error, barID int) {
	ew.Lock()
	ew.err = err
	ew.barID = barID
	ew.Unlock()
}

func (ew *errorWrapper) reset() {
	ew.Lock()
	ew.err = nil
	ew.Unlock()
}

type title struct {
	decor.Decorator
	name  string
	msgCh <-chan string
	msg   string
	count int
	limit int
}

func (d *title) Decor(stat decor.Statistics) (string, int) {
	if d.count == 0 {
		select {
		case msg := <-d.msgCh:
			d.count = d.limit
			d.msg = msg
		default:
			return d.Decorator.Decor(stat)
		}
	}
	d.count--
	_, _ = d.Format("")
	return fmt.Sprintf("%s %s", d.name, d.msg), math.MaxInt
}

func newTitleDecorator(name string, msgCh <-chan string, limit int) decor.Decorator {
	return &title{
		Decorator: decor.Name(name),
		name:      name,
		msgCh:     msgCh,
		limit:     limit,
	}
}
