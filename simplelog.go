package simplelog

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

type Logger struct {
	Writer io.Writer

	// timestamp format
	TimeFormat string

	// timestamp style
	TimeStampStyle func(a ...any) string

	// log level styles
	Styles map[LogLevel]func(a ...any) string

	// strip message from spaces before output
	StripMessages bool

	// Minimum log level of messages
	Level LogLevel

	// Marker of trimmed messages
	TrimMarker string

	// MinProgressUpdatePeriod is used to limit progress update speed
	MinProgressUpdatePeriod time.Duration

	// MaxProgressUpdatePeriod is used to force uptating progress indicator if there is no ticks in last period
	MaxProgressUpdatePeriod time.Duration

	// Disable color output
	DisableColor bool

	// is output to terminal
	isTerminal bool

	// last written progress message length
	lastProgressLineWidth int

	// Timestamp of last written progress message
	lastProgressUpdateTime time.Time

	ticker *time.Ticker

	Progresses        *Progress
	PrintProgressFunc func(log *Logger)

	// mutex to prevent race conditions
	mu *sync.Mutex
}

// NewLogger returns new logger which writes messages to `w`.
func NewLogger(w io.Writer) *Logger {
	logger := &Logger{
		Writer:         w,
		TimeStampStyle: defaultTimestampStyle,
		Styles:         make(map[LogLevel]func(a ...any) string),
		Level:          defaulLogLevel,
		TrimMarker:     defaultTrimMarker,
		ticker:         time.NewTicker(defaultMaxProgressUpdatePeriod),
		Progresses: &Progress{
			tickChan:      make(chan struct{}),
			finishChan:    make(chan struct{}),
			ProgressItems: make(map[*ProgressItem]struct{}),
			spinnerChars:  []rune{rune(0xee06), rune(0xee07), rune(0xee08), rune(0xee09), rune(0xee0a), rune(0xee0b)}},
		PrintProgressFunc:       defaultPrintProgressFunc,
		MaxProgressUpdatePeriod: defaultMaxProgressUpdatePeriod,
		mu:                      new(sync.Mutex)}

	logger.Progresses.logger = logger
	logger.ticker.Stop()

	go func() {
		for {
			select {
			case <-logger.Progresses.tickChan:
				logger.printProgress()
				logger.ticker.Reset(logger.MaxProgressUpdatePeriod)
			case <-logger.ticker.C:
				logger.printProgress()
			case <-logger.Progresses.finishChan:
				if logger.Progresses.ActiveTaskCount() == 0 {
					logger.ticker.Stop()
				}
			}
		}
	}()

	logger.Styles[LogLevelTrace] = defaultTraceStyle
	logger.Styles[LogLevelDebug] = defaultDebugStyle
	// logger.Styles[LogLevelInfo] = &defaultInfoStyle
	logger.Styles[LogLevelWarn] = defaultWarningStyle
	logger.Styles[LogLevelError] = defaultErrorStyle
	logger.Styles[LogLevelFatal] = defaultFatalStyle
	logger.Styles[LogLevelProgress] = defaultProgressStyle

	if f, ok := w.(*os.File); ok {
		logger.isTerminal = term.IsTerminal(int(f.Fd()))
	}

	if logger.isTerminal {
		logger.TimeFormat = defaultTerminalTimestampFormat
	} else {
		logger.TimeFormat = defaultFileTimestampFormat
	}

	return logger
}

func levelSymbol(logLevel LogLevel) string {
	switch logLevel {
	case LogLevelTrace:
		return "TRC"
	case LogLevelDebug:
		return "DBG"
	case LogLevelInfo:
		return "INF"
	case LogLevelWarn:
		return "WRN"
	case LogLevelError:
		return "ERR"
	case LogLevelFatal:
		return "FTL"
	}

	return "???"
}

// TerminalWidth returns current terminal width.
func (l *Logger) TerminalWidth() int {
	if !l.isTerminal {
		return 0
	}

	f, ok := l.Writer.(*os.File)
	if !ok {
		return 0
	}

	w, _, err := term.GetSize(int(f.Fd()))
	if err != nil {
		return 0
	}

	return w
}

func (l *Logger) Trace(a ...any) (n int, err error) {
	return l.Print(LogLevelTrace, a...)
}

func (l *Logger) Debug(a ...any) (n int, err error) {
	return l.Print(LogLevelDebug, a...)
}

func (l *Logger) Info(a ...any) (n int, err error) {
	return l.Print(LogLevelInfo, a...)
}

func (l *Logger) Warn(a ...any) (n int, err error) {
	return l.Print(LogLevelWarn, a...)
}

func (l *Logger) Error(a ...any) (n int, err error) {
	return l.Print(LogLevelError, a...)
}

func (l *Logger) Fatal(a ...any) {
	l.Print(LogLevelFatal, a...)

	os.Exit(1)
}

func (l *Logger) Traceln(a ...any) (n int, err error) {
	return l.Println(LogLevelTrace, a...)
}

func (l *Logger) Debugln(a ...any) (n int, err error) {
	return l.Println(LogLevelDebug, a...)
}

func (l *Logger) Infoln(a ...any) (n int, err error) {
	return l.Println(LogLevelInfo, a...)
}

func (l *Logger) Warnln(a ...any) (n int, err error) {
	return l.Println(LogLevelWarn, a...)
}

func (l *Logger) Errorln(a ...any) (n int, err error) {
	return l.Println(LogLevelError, a...)
}

func (l *Logger) Fatalln(a ...any) {
	l.Println(LogLevelError, a...)

	if f, ok := l.Writer.(*os.File); ok {
		f.Sync()
	}

	os.Exit(1)
}

func (l *Logger) Tracef(format string, a ...any) (n int, err error) {
	return l.Printf(LogLevelInfo, format, a...)
}

func (l *Logger) Debugf(format string, a ...any) (n int, err error) {
	return l.Printf(LogLevelDebug, format, a...)
}

func (l *Logger) Infof(format string, a ...any) (n int, err error) {
	return l.Printf(LogLevelInfo, format, a...)
}

func (l *Logger) Warnf(format string, a ...any) (n int, err error) {
	return l.Printf(LogLevelWarn, format, a...)
}

func (l *Logger) Errorf(format string, a ...any) (n int, err error) {
	return l.Printf(LogLevelError, format, a...)
}

func (l *Logger) Fatalf(format string, a ...any) {
	l.Printf(LogLevelFatal, format, a...)

	os.Exit(1)
}

func (l *Logger) NewProcess(title string, f func(p *ProgressItem)) {
	l.NewProcessEstimated(title, 0, f)
}

func (l *Logger) NewProcessEstimated(title string, estimated uint, f func(p *ProgressItem)) {
	p := l.NewProgress(title, estimated)
	l.Progresses.tickChan <- struct{}{}
	f(p)
	p.Finish(title)
}

func (l *Logger) timestamp(t time.Time) string {
	if l.TimeFormat == "" {
		return ""
	}

	if !l.isTerminal || l.DisableColor {
		return t.Format(l.TimeFormat)
	}

	return l.TimeStampStyle(t.Format(l.TimeFormat))
}

func (l *Logger) prefix(logLevel LogLevel) string {
	return fmt.Sprintf("|%s|", levelSymbol(logLevel))
}

func (l *Logger) Print(logLevel LogLevel, a ...any) (n int, err error) {
	return l.p(logLevel, fmt.Sprint(a...))
}

func (l *Logger) Progress(a ...any) (n int, err error) {
	if !l.isTerminal {
		return 0, nil
	}

	return l.p(LogLevelProgress, fmt.Sprint(a...))
}

func (l *Logger) Progressln(a ...any) (n int, err error) {
	if !l.isTerminal {
		return 0, nil
	}

	return l.p(LogLevelProgress, fmt.Sprintln(a...))
}

func (l *Logger) Progressf(format string, a ...any) (n int, err error) {
	if !l.isTerminal {
		return 0, nil
	}

	return l.p(LogLevelProgress, fmt.Sprintf(format, a...))
}

func (l *Logger) Printf(logLevel LogLevel, format string, a ...any) (n int, err error) {
	return l.p(logLevel, fmt.Sprintf(format, a...))
}

func (l *Logger) Println(logLevel LogLevel, a ...any) (n int, err error) {
	s := fmt.Sprintln(a...)
	return l.p(logLevel, s[:len(s)-1])
}

func (l *Logger) clear() (n int, err error) {
	if !l.isTerminal {
		return 0, nil
	}

	return l.Writer.Write([]byte(strings.Repeat(" ", l.TerminalWidth()) + "\r"))
}

func (l *Logger) p(logLevel LogLevel, s string) (n int, err error) {
	timeStamp := time.Now()

	if logLevel == LogLevelProgress {
		if l.MinProgressUpdatePeriod > 0 && timeStamp.Sub(l.lastProgressUpdateTime) < l.MinProgressUpdatePeriod {
			return
		}

		l.lastProgressUpdateTime = timeStamp
	}

	if logLevel < l.Level {
		return 0, nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	msg := &msg{
		TimeStamp: l.timestamp(timeStamp),
		Text:      s,
	}

	if l.StripMessages {
		msg.Text = strings.TrimSpace(msg.Text)
	}

	if l.isTerminal {
		if logLevel == LogLevelProgress {
			msg.fit(l.TerminalWidth(), l.TrimMarker)
		}

		if msg.TimeStamp != "" && !l.DisableColor {
			msg.TimeStamp = l.TimeStampStyle(msg.TimeStamp)
		}
		if !l.DisableColor {
			style, exists := l.Styles[logLevel]
			if exists && style != nil {
				msg.Text = l.Styles[logLevel](msg.Text)
			}
		}
	} else {
		msg.Prefix = l.prefix(logLevel)
	}

	str := msg.String()
	w := lipgloss.Width(str)

	if l.isTerminal && w < l.lastProgressLineWidth {
		str += strings.Repeat(" ", max(min(l.lastProgressLineWidth-w, l.TerminalWidth()-w), 0))
		l.lastProgressLineWidth = 0
	}

	if logLevel == LogLevelProgress {
		l.lastProgressLineWidth = w
	}

	if logLevel == LogLevelProgress {
		str += "\r"
	} else {
		str += "\n"
	}

	return l.Writer.Write([]byte(str))
}

func (l *Logger) printProgress() {
	if l.MinProgressUpdatePeriod == 0 {
		l.PrintProgressFunc(l)
		return
	}

	if time.Since(l.lastProgressUpdateTime) >= l.MinProgressUpdatePeriod {
		l.PrintProgressFunc(l)
		l.lastProgressUpdateTime = time.Now()
	}
}

// NewProgress returns new progress counter with specified `estimated` value.
func (l *Logger) NewProgress(title string, estimated uint) *ProgressItem {
	return l.NewProgressWithPeriodSize(title, estimated, DEFAULT_PERIOD_DURATION)
}

// NewProgress returns new progress counter with specified `estimated` value and custom period of until calculation.
func (l *Logger) NewProgressWithPeriodSize(title string, estimated uint, periodSize time.Duration) *ProgressItem {
	p := l.newProgress(title, estimated, periodSize)

	l.Progresses.mu.Lock()
	l.Progresses.ProgressItems[p] = struct{}{}
	l.Progresses.mu.Unlock()

	return p
}
