package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryLogger(t *testing.T) {
	logger := NewMemoryLogger()

	msg1, _ := NewMessage("test1")
	if err := logger.Log(*msg1); err != nil {
		t.Fatal(err)
	}

	msg2, _ := NewMessage("test2")
	if err := logger.Log(*msg2); err != nil {
		t.Fatal(err)
	}

	msg3, _ := NewMessage("test3")
	if err := logger.Log(*msg3); err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, []Message{
		*msg1,
		*msg2,
		*msg3,
	}, logger.messages)
}
