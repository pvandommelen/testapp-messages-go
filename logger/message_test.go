package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructsMessage(t *testing.T) {
	msg, err := NewMessage("Hello World")
	assert.Nil(t, err)
	assert.Equal(t, "Hello World", msg.Message())
}

func TestMessageCannotBeEmpty(t *testing.T) {
	msg, err := NewMessage("")
	assert.NotNil(t, err)
	assert.Nil(t, msg)
}
