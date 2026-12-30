package simplelog

import (
	"time"

	"github.com/fatih/color"
)

type ProgressItem struct {
	progress *Progress

	title string

	periods []*Period

	periodSize time.Duration

	elapsed   uint
	estimated uint
	until     time.Time
}

func (l *Logger) newProgress(title string, estimated uint, periodSize time.Duration) *ProgressItem {
	now := time.Now()

	t := &ProgressItem{
		progress:   l.Progresses,
		title:      title,
		estimated:  estimated,
		periodSize: periodSize,
		periods: []*Period{{
			startTime: now,
			endTime:   now,
			processed: 0}}}

	return t
}

func (p *ProgressItem) lastCompletePeriod() *Period {
	if len(p.periods) > 1 {
		return p.periods[len(p.periods)-2]
	}

	return p.periods[len(p.periods)-1]
}

func (p *ProgressItem) tick(t time.Time, change uint) {
	p.progress.mu.Lock()
	p.elapsed += change

	lastPeriod := p.periods[len(p.periods)-1]
	lastPeriod.processed += change
	lastPeriod.endTime = t

	needRecalcUntil := false

	if t.Sub(lastPeriod.startTime) > p.periodSize {
		needRecalcUntil = true
		p.periods = append(p.periods, &Period{startTime: t, endTime: t, processed: 0})
	}

	if needRecalcUntil || len(p.periods) == 1 {
		if p.elapsed < p.estimated {
			p.until = t.Add(time.Second * time.Duration(float64(p.estimated-p.elapsed)/p.lastCompletePeriod().speed()))
		} else {
			p.until = time.Now()
		}
	}
	p.progress.mu.Unlock()

	p.progress.tickChan <- struct{}{}
}

// IncrementProgress adds `delta“, to the task counter.
func (p *ProgressItem) IncrementProgress(delta uint) {
	now := time.Now()

	//p.progress.mu.Lock()
	p.tick(now, delta)
	//p.progress.mu.Unlock()
}

func (p *ProgressItem) Percent() uint {
	if p.estimated-p.elapsed == 0 {
		return 100
	}

	return p.elapsed * 100 / p.estimated
}

func (p *ProgressItem) Finish(msg string) {
	p.progress.mu.Lock()
	delete(p.progress.ProgressItems, p)
	p.progress.mu.Unlock()

	if msg != "" {
		p.progress.logger.Info(color.New(color.FgGreen).Sprint("🗸") + " " + msg)
	} else {
		p.progress.logger.clear()
	}

	p.progress.finishChan <- struct{}{}
}

func (p *ProgressItem) Periods(count uint) []*Period { return p.periods }
func (p *ProgressItem) Elapsed() uint                { return p.elapsed }
func (p *ProgressItem) Estimated() uint              { return p.estimated }
