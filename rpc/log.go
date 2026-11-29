package rpc

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

var (
	// TimeFormat is the timestamp layout of each log line.
	TimeFormat = "2006/01/02 15:04:05.000"

	// Output is where the default logger writes to.
	Output io.Writer = os.Stdout

	// DefaultLogger is the logger used by rpc, at LevelInfo by default.
	DefaultLogger Logger = &logger{level: LevelInfo}

	loggerMux sync.RWMutex
	outputMux sync.RWMutex
)

// logOutput returns the current Output under the output mutex.
func logOutput() io.Writer {
	outputMux.RLock()
	w := Output
	outputMux.RUnlock()
	return w
}

// SetOutput replaces Output under the output mutex. Assigning the Output
// variable directly is only safe before logging starts.
func SetOutput(w io.Writer) {
	outputMux.Lock()
	Output = w
	outputMux.Unlock()
}

// setOutput replaces Output and returns the previous writer.
func setOutput(w io.Writer) io.Writer {
	outputMux.Lock()
	old := Output
	Output = w
	outputMux.Unlock()
	return old
}

// logTimeFormat returns the timestamp layout under the output mutex.
func logTimeFormat() string {
	outputMux.RLock()
	f := TimeFormat
	outputMux.RUnlock()
	return f
}

// SetTimeFormat replaces TimeFormat under the output mutex. Assigning the
// TimeFormat variable directly is only safe before logging starts.
func SetTimeFormat(format string) {
	outputMux.Lock()
	TimeFormat = format
	outputMux.Unlock()
}

const (
	// LevelAll enables all logs.
	LevelAll = iota
	// LevelDebug is for debug logs, usually disabled in production.
	LevelDebug
	// LevelInfo is the default level.
	LevelInfo
	// LevelWarn is for warnings.
	LevelWarn
	// LevelError is for errors.
	LevelError
	// LevelNone disables all logs.
	LevelNone
)

// Logger is the logging interface used by rpc.
type Logger interface {
	SetLevel(lvl int)
	Debug(format string, v ...interface{})
	Info(format string, v ...interface{})
	Warn(format string, v ...interface{})
	Error(format string, v ...interface{})
}

// currentLogger returns DefaultLogger under the logger mutex.
func currentLogger() Logger {
	loggerMux.RLock()
	l := DefaultLogger
	loggerMux.RUnlock()
	return l
}

// SetLogger replaces DefaultLogger.
func SetLogger(l Logger) {
	loggerMux.Lock()
	DefaultLogger = l
	loggerMux.Unlock()
}

// SetLevel sets the level of DefaultLogger. An invalid level is reported to
// Output and ignored.
func SetLevel(lvl int) {
	switch lvl {
	case LevelAll, LevelDebug, LevelInfo, LevelWarn, LevelError, LevelNone:
		if l := currentLogger(); l != nil {
			l.SetLevel(lvl)
		}
	default:
		_, _ = fmt.Fprintf(logOutput(), "invalid log level: %v", lvl)
	}
}

// logger is the default Logger implementation, writing to Output.
type logger struct {
	mux   sync.Mutex
	level int
}

// SetLevel sets the minimum level to log. An invalid level is ignored.
func (l *logger) SetLevel(lvl int) {
	switch lvl {
	case LevelAll, LevelDebug, LevelInfo, LevelWarn, LevelError, LevelNone:
		l.mux.Lock()
		l.level = lvl
		l.mux.Unlock()
	default:
		_, _ = fmt.Fprintf(logOutput(), "invalid log level: %v", lvl)
	}
}

// enabled reports whether a line at level is visible.
func (l *logger) enabled(level int) bool {
	l.mux.Lock()
	defer l.mux.Unlock()
	return level >= l.level
}

// Debug writes a message to Output at LevelDebug.
func (l *logger) Debug(format string, v ...interface{}) {
	if l.enabled(LevelDebug) {
		_, _ = fmt.Fprintf(logOutput(), time.Now().Format(logTimeFormat())+" [DBG] "+format+"\n", v...)
	}
}

// Info writes a message to Output at LevelInfo.
func (l *logger) Info(format string, v ...interface{}) {
	if l.enabled(LevelInfo) {
		_, _ = fmt.Fprintf(logOutput(), time.Now().Format(logTimeFormat())+" [INF] "+format+"\n", v...)
	}
}

// Warn writes a message to Output at LevelWarn.
func (l *logger) Warn(format string, v ...interface{}) {
	if l.enabled(LevelWarn) {
		_, _ = fmt.Fprintf(logOutput(), time.Now().Format(logTimeFormat())+" [WRN] "+format+"\n", v...)
	}
}

// Error writes a message to Output at LevelError.
func (l *logger) Error(format string, v ...interface{}) {
	if l.enabled(LevelError) {
		_, _ = fmt.Fprintf(logOutput(), time.Now().Format(logTimeFormat())+" [ERR] "+format+"\n", v...)
	}
}

// Debug logs a message at LevelDebug via DefaultLogger, if it is not nil.
func Debug(format string, v ...interface{}) {
	if l := currentLogger(); l != nil {
		l.Debug(format, v...)
	}
}

// Info logs a message at LevelInfo via DefaultLogger, if it is not nil.
func Info(format string, v ...interface{}) {
	if l := currentLogger(); l != nil {
		l.Info(format, v...)
	}
}

// Warn logs a message at LevelWarn via DefaultLogger, if it is not nil.
func Warn(format string, v ...interface{}) {
	if l := currentLogger(); l != nil {
		l.Warn(format, v...)
	}
}

// Error logs a message at LevelError via DefaultLogger, if it is not nil.
func Error(format string, v ...interface{}) {
	if l := currentLogger(); l != nil {
		l.Error(format, v...)
	}
}
