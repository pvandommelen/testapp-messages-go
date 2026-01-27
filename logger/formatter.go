package logger

import "fmt"

type MessageFormatter interface {
	Format(message Message) (*Message, error)
}

type PrefixMessageFormatter struct {
	prefix string
}

func NewPrefixMessageFormatter(prefix string) *PrefixMessageFormatter {
	return &PrefixMessageFormatter{prefix: prefix}
}

func (f PrefixMessageFormatter) Format(message Message) (*Message, error) {
	prefixed, err := NewMessage(fmt.Sprintf("%s%s", f.prefix, message.Message()))
	if err != nil {
		return nil, fmt.Errorf("constructing prefixed message: %s", err)
	}
	return prefixed, nil
}
