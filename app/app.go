package app

import (
	"database/sql"
	"errors"
	"sync"
	"testapp_messages_go/app/repository"
	"testapp_messages_go/logger"
	"time"
)

type App struct {
	db         *sql.DB
	repository repository.MessageRepository
	logger     logger.Logger
	wg         *sync.WaitGroup
}

func (a *App) Shutdown() error {
	// https://stackoverflow.com/a/32843750
	timeout := 1 * time.Second
	c := make(chan struct{})
	go func() {
		defer close(c)
		a.wg.Wait()
	}()
	select {
	case <-c:
		return nil
	case <-time.After(timeout):
		return errors.New("shutdown timed out")
	}
}

func (a *App) Repository() repository.MessageRepository {
	return a.repository
}

func (a *App) Logger() logger.Logger {
	return a.logger
}

func NewApp(options *Options) (*App, error) {
	repo, err := repository.NewSqliteRepository(options.db)
	if err != nil {
		return nil, err
	}
	wg := sync.WaitGroup{}
	return &App{
		db:         options.db,
		repository: repo,
		logger:     repository.NewRepositoryLogger(&wg, repo),
		wg:         &wg,
	}, nil
}

type Options struct {
	db *sql.DB
}

func NewOptions(db *sql.DB) *Options {
	return &Options{db: db}
}

type ActionScoped struct {
	app              *App
	actionPrefix     string
	formatterFactory func() logger.MessageFormatter
	loggerFactory    func() logger.Logger
}

func (a *App) Action(actionPrefix string) *ActionScoped {
	formatterFactory := sync.OnceValue(func() logger.MessageFormatter {
		return logger.NewPrefixMessageFormatter(actionPrefix)
	})
	return &ActionScoped{
		app:              a,
		actionPrefix:     actionPrefix,
		formatterFactory: formatterFactory,
		loggerFactory: sync.OnceValue(func() logger.Logger {
			return logger.NewFormattingLogger(formatterFactory(), a.logger)
		}),
	}
}

func (a *ActionScoped) Logger() logger.Logger {
	return a.loggerFactory()
}

func (a *ActionScoped) Repository() repository.MessageRepository {
	return a.app.repository
}

func (a *ActionScoped) Formatter() logger.MessageFormatter {
	return a.formatterFactory()
}

func (a *ActionScoped) transaction() (*TransactionScoped, error) {
	tx, err := a.app.db.Begin()
	if err != nil {
		return nil, err
	}
	return &TransactionScoped{
		app: a,
		tx:  tx,
	}, nil
}

func (a *ActionScoped) WithinTransaction(f func(*TransactionScoped) (interface{}, error)) (interface{}, error) {
	tx, err := a.transaction()
	if err != nil {
		return nil, err
	}
	defer tx.rollback()

	res, err := f(tx)
	if err != nil {
		return nil, err
	}
	err = tx.commit()
	if err != nil {
		return nil, err
	}
	return res, nil
}

type TransactionScoped struct {
	app *ActionScoped
	tx  *sql.Tx
}

func (t *TransactionScoped) Log(message logger.Message) error {
	formatted, err := t.app.Formatter().Format(message)
	if err != nil {
		return err
	}
	err = repository.InsertMessage(t.tx, *formatted)
	if err != nil {
		return err
	}
	return nil
}

func (t *TransactionScoped) commit() error {
	return t.tx.Commit()
}

func (t *TransactionScoped) rollback() error {
	return t.tx.Rollback()
}
