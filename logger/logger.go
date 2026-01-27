package logger

import (
	"os"
	"sync"
)

type Logger interface {
	Log(message Message) error
}

type StdOutLogger struct{}

func (logger *StdOutLogger) Log(message Message) error {
	println(message.Message())
	return nil
}

type StdErrLogger struct{}

func (logger *StdErrLogger) Log(message Message) error {
	_, err := os.Stderr.WriteString(message.Message())
	return err
}

type MemoryLogger struct {
	mutex    sync.Mutex
	messages []Message
}

func NewMemoryLogger() *MemoryLogger {
	return &MemoryLogger{}
}
func (logger *MemoryLogger) Log(message Message) error {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()
	logger.messages = append(logger.messages, message)
	return nil
}

type FormattingLogger struct {
	formatter MessageFormatter
	logger    Logger
}

func NewFormattingLogger(formatter MessageFormatter, logger Logger) *FormattingLogger {
	return &FormattingLogger{formatter: formatter, logger: logger}
}
func (logger *FormattingLogger) Log(message Message) error {
	prefixed, err := logger.formatter.Format(message)
	if err != nil {
		return err
	}
	err = logger.logger.Log(*prefixed)
	if err != nil {
		return err
	}
	return nil
}
