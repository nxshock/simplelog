package simplelog

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
)

const (
	defaultFileTimestampFormat     = "2006-01-02 15:04:05"
	defaultTerminalTimestampFormat = "15:04:05"
	defaulLogLevel                 = LogLevelInfo
	defaultTrimMarker              = "…"

	DEFAULT_PERIOD_DURATION = time.Minute
)

var (
	defaultTimestampStyle = color.New(color.FgHiBlack).SprintFunc()
	defaultTraceStyle     = color.New(color.FgHiBlack).SprintFunc()
	defaultDebugStyle     = color.New(color.FgHiBlack).SprintFunc()
	// defaultInfoStyle uses default terminal foreground color
	defaultWarningStyle  = color.New(color.FgYellow).SprintFunc()
	defaultErrorStyle    = color.New(color.FgRed).SprintFunc()
	defaultFatalStyle    = color.New(color.FgRed).SprintFunc()
	defaultProgressStyle = color.New(color.FgHiBlack).SprintFunc()

	defaultMaxProgressUpdatePeriod = time.Second

	defaultProgressMessage = func(l *Logger) string {
		if estimated := l.Progresses.Estimated(); estimated > 0 {
			if tc := l.Progresses.ActiveTaskCount(); tc > 1 {
				return fmt.Sprintf("%s / %s (%s)",
					shortify(l.Progresses.Elapsed()),
					shortify(estimated),
					shortify(tc))
			} else {
				return fmt.Sprintf("%s / %s",
					shortify(l.Progresses.Elapsed()),
					shortify(estimated))
			}
		}

		if tc := l.Progresses.ActiveTaskCount(); tc > 1 {
			return fmt.Sprintf("%s (%d)",
				shortify(l.Progresses.Elapsed()),
				l.Progresses.ActiveTaskCount())
		}

		return fmt.Sprintf("%s", shortify(l.Progresses.Elapsed()))
	}

	verticalProgressBarItems = []string{" ", string(rune(0x2581)), string(rune(0x2582)), string(rune(0x2583)), string(rune(0x2584)), string(rune(0x2585)), string(rune(0x2586)), string(rune(0x2587)), string(rune(0x2588))}

	defaultPrintProgressFunc = func(l *Logger) {
		msg := defaultProgressMessage(l)
		termWidth := l.TerminalWidth()

		percent := l.Progresses.Percent()
		percentLimited := min(percent, 100) // prevent progress overflow
		percentStr := fmt.Sprintf(" %2d%%", percent)
		timeLeftStr := l.Progresses.Remaining().LastPeriod().Truncate(time.Second).String() + " "
		w := termWidth - len(l.TimeFormat) - len(msg) - len(percentStr) - len(timeLeftStr) - 2

		if w < 5 {
			// use vertical progressbar
			l.Progress(verticalProgressBarItems[int(percentLimited)*(len(verticalProgressBarItems)-1)/100] + " " + msg)
			return
		}

		if w+len(percentStr) > termWidth/2 {
			w = termWidth/2 - len(percentStr)
		}

		fill := int(uint(w) * percentLimited / 100)

		progressBar := []rune(strings.Repeat(string(rune(0xee04)), fill) + strings.Repeat(string(rune(0xee01)), w-fill))
		if progressBar[0] == 0xee01 {
			progressBar[0] = 0xee00
		} else {
			progressBar[0] = 0xee03
		}

		if progressBar[len(progressBar)-1] == 0xee01 {
			progressBar[len(progressBar)-1] = 0xee02
		} else {
			progressBar[len(progressBar)-1] = 0xee05
		}

		l.Progress(msg + strings.Repeat(" ", termWidth-w-len(msg)-len(l.TimeFormat)-len(percentStr)-len(timeLeftStr)-1) + timeLeftStr + string(progressBar) + percentStr)
	}
)
