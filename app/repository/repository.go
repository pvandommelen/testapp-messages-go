package repository

import (
	"iter"
	"testapp_messages_go/logger"
)

type MessageRepository interface {
	Insert(message logger.Message) error
	Query() (iter.Seq[logger.Message], error)
	Clear() error
}
