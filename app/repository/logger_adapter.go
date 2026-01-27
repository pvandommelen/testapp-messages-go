package repository

import (
	"sync"
	"testapp_messages_go/logger"
)

type RepositoryLogger struct {
	repository MessageRepository
	wg         *sync.WaitGroup
}

func NewRepositoryLogger(wg *sync.WaitGroup, repository MessageRepository) *RepositoryLogger {
	return &RepositoryLogger{
		repository: repository,
		wg:         wg,
	}
}

func (r *RepositoryLogger) Log(message logger.Message) error {
	r.wg.Go(func() {
		_ = r.repository.Insert(message)
	})
	return nil
}
