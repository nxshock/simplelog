package simplelog

import (
	"sync"
	"time"
)

type Progress struct {
	ProgressItems map[*ProgressItem]struct{}

	logger *Logger

	tickChan        chan struct{}
	lastProgressMsg string
	finishChan      chan struct{}

	spinnerChars []rune
	spinnerIdx   int

	mu sync.RWMutex
}

func (p *Progress) nextSpinnerRune() (result string) {
	result = string(p.spinnerChars[p.spinnerIdx])

	p.spinnerIdx++
	if p.spinnerIdx >= len(p.spinnerChars) {
		p.spinnerIdx = 0
	}

	return
}

func (p *Progress) elapsed() uint {
	elapsed := uint(0)

	for k := range p.ProgressItems {
		elapsed += k.elapsed
	}

	return elapsed
}

func (p *Progress) Elapsed() uint {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.elapsed()
}

func (p *Progress) estimated() uint {
	estimated := uint(0)

	for k := range p.ProgressItems {
		estimated += k.estimated
	}

	return estimated
}

func (p *Progress) Estimated() uint {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.estimated()
}

func (p *Progress) Periods(count uint) []*Period {
	var periods []*Period

	p.mu.RLock()
	for k := range p.ProgressItems {
		periods = append(periods, k.Periods(count)...)
	}
	p.mu.RUnlock()

	return mergePeriods(periods, time.Minute) // TODO: change period size
}

func (p *Progress) activeTaskCount() uint {
	return uint(len(p.ProgressItems))
}

func (p *Progress) ActiveTaskCount() uint {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.activeTaskCount()
}

func (p *Progress) Speed() *SpeedCalculator {
	return newSpeedCalculator(p)
}

func (p *Progress) Remaining() *RemainingCalculator {
	return newRemainingCalculator(p)
}

func (p *Progress) Until() *UntilCalculator {
	return newUntilCalculator(p)
}

func (p *Progress) percent() uint {
	if p.estimated() == 0 {
		return 100
	}

	return p.elapsed() * 100 / p.estimated()
}

func (p *Progress) Percent() uint {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.percent()
}
