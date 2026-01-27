package logger

import "errors"

type Message struct {
	message string
}

func (m *Message) Message() string {
	return m.message
}

const MessageMaxLength = 200

func NewMessage(message string) (*Message, error) {
	if message == "" {
		return nil, errors.New("message is empty")
	}
	if len(message) > MessageMaxLength {
		return nil, errors.New("message is too long")
	}
	return &Message{message: message}, nil
}
