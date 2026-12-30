package simplelog

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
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
			if tc := l.Progresses.activeTaskCount(); tc > 1 {
				return fmt.Sprintf("[%s/%s] (%s)",
					shortify(l.Progresses.Elapsed()),
					shortify(estimated),
					shortify(tc))
			} else {
				return fmt.Sprintf("[%s/%s]",
					shortify(l.Progresses.Elapsed()),
					shortify(estimated))
			}
		}

		if tc := l.Progresses.activeTaskCount(); tc > 1 {
			if l.Progresses.Elapsed() == 0 {
				return fmt.Sprintf("(%d)", l.Progresses.activeTaskCount())
			} else {
				return fmt.Sprintf("[%s] (%d)", shortify(l.Progresses.Elapsed()), l.Progresses.activeTaskCount())
			}
		}

		if l.Progresses.Elapsed() != 0 {
			return fmt.Sprintf("[%s]", shortify(l.Progresses.Elapsed()))
		}

		return ""
	}

	verticalProgressBarItems = []string{" ", string(rune(0x2581)), string(rune(0x2582)), string(rune(0x2583)), string(rune(0x2584)), string(rune(0x2585)), string(rune(0x2586)), string(rune(0x2587)), string(rune(0x2588))}

	defaultPrintProgressFunc = func(l *Logger) {
		if !l.isTerminal {
			return
		}

		titles := make([]string, 0, len(l.Progresses.ProgressItems))
		for v := range l.Progresses.ProgressItems {
			titles = append(titles, v.title)
		}
		sort.Strings(titles)
		termWidth := l.TerminalWidth()
		timeLeftStr := l.Progresses.Remaining().LastPeriod().Truncate(time.Second).String() + " "
		timeStampStr := l.TimeFormat + " "

		progressStr := defaultProgressMessage(l)
		if progressStr != "" {
			progressStr += " "
		}

		leftPart := l.Progresses.nextSpinnerRune() + " " +
			progressStr +
			strings.Join(titles, ", ")

		if lipgloss.Width(leftPart) > (termWidth/2 - lipgloss.Width(timeLeftStr) - 1) {
			leftPart = leftPart[:termWidth/2-lipgloss.Width(timeLeftStr)] + "… "
		}

		percent := l.Progresses.percent()
		percentLimited := min(percent, 100) // prevent progress overflow
		percentStr := fmt.Sprintf(" %2d%%", percent)
		progressBarLen := termWidth/2 - lipgloss.Width(timeStampStr+percentStr)

		if l.Progresses.estimated() == 0 {
			if l.Progresses.elapsed() == 0 {
				if l.Progresses.ActiveTaskCount() > 0 { // TODO: if removed condition empty progress message sometimes displayed
					l.Progress(leftPart + "…")
				}
			} else {
				l.Progress(leftPart + "…")
			}
			return
		} else {
			leftPart += strings.Repeat(" ", termWidth/2-lipgloss.Width(leftPart+timeLeftStr))
			leftPart += timeLeftStr
		}

		if progressBarLen < 5 {
			// use vertical progressbar
			l.Progress(verticalProgressBarItems[int(percentLimited)*(len(verticalProgressBarItems)-1)/100] + leftPart)
			return
		}

		if progressBarLen+lipgloss.Width(percentStr) > termWidth/2 {
			progressBarLen = termWidth/2 - lipgloss.Width(percentStr)
		}

		fill := int(uint(progressBarLen) * percentLimited / 100)

		progressBar := []rune(strings.Repeat(string(rune(0xee04)), fill) + strings.Repeat(string(rune(0xee01)), progressBarLen-fill))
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

		l.Progress(leftPart + string(progressBar) + percentStr)
	}
)
