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

	defaultProgressMessage = func(l *Logger) string {
		if estimated := l.Progresses.Estimated(); estimated > 0 {
			if tc := l.Progresses.ActiveTaskCount(); tc > 1 {
				return fmt.Sprintf("[%2d%%] %s / %s (%s), %s",
					l.Progresses.Percent(),
					shortify(l.Progresses.Elapsed()),
					shortify(estimated),
					shortify(tc),
					l.Progresses.Remaining().LastPeriod().Truncate(time.Second))
			} else {
				return fmt.Sprintf("[%2d%%] %s / %s, %s",
					l.Progresses.Percent(),
					shortify(l.Progresses.Elapsed()),
					shortify(estimated),
					l.Progresses.Remaining().LastPeriod().Truncate(time.Second))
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

		w := l.TerminalWidth() - len(l.TimeFormat) - len(msg) - 2

		percent := l.Progresses.Percent()

		if w < 5 {
			// use vertical progressbar
			l.Progress(verticalProgressBarItems[int(percent)*(len(verticalProgressBarItems)-1)/100] + " " + msg)
			return
		}

		fill := int(uint(w) * percent / 100)

		s := []rune(strings.Repeat(string(rune(0xee04)), fill) + strings.Repeat(string(rune(0xee01)), w-fill))
		if s[0] == 0xee01 {
			s[0] = 0xee00
		} else {
			s[0] = 0xee03
		}

		if s[len(s)-1] == 0xee01 {
			s[len(s)-1] = 0xee02
		} else {
			s[len(s)-1] = 0xee05
		}

		l.Progress(msg + " " + string(s))
	}
)
