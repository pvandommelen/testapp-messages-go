package main

import (
	"fmt"
	"log"
	"os"
	"testapp_messages_go/app"
	"testapp_messages_go/app/sqlite"
	"testapp_messages_go/logger"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:                   "testapp_messages_go_cli",
	DisableFlagsInUseLine: true,
}

var insertCmd = &cobra.Command{
	Use:                   "insert",
	DisableFlagsInUseLine: true,
	GroupID:               "management",
	Short:                 "Raw insert",
	Args:                  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		message, err := logger.NewMessage(args[0])
		if err != nil {
			return fmt.Errorf("creating message: %s", err)
		}
		if err := cliScopedApp.Repository().Insert(*message); err != nil {
			return fmt.Errorf("inserting message: %s", err)
		}
		fmt.Println("Inserted message")
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:                   "list",
	DisableFlagsInUseLine: true,
	GroupID:               "management",
	Short:                 "List all messages",
	Args:                  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		query, err := cliScopedApp.Repository().Query()
		if err != nil {
			return err
		}

		messages := make([]logger.Message, 0)
		for u := range query {
			messages = append(messages, u)
		}

		fmt.Printf("Total messages: %d\n", len(messages))
		for _, message := range messages {
			fmt.Println(message.Message())
		}
		return nil
	},
}

var clearCmd = &cobra.Command{
	Use:                   "clear",
	DisableFlagsInUseLine: true,
	GroupID:               "management",
	Short:                 "Clear all messages",
	Args:                  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cliScopedApp.Repository().Clear()
		if err != nil {
			return err
		}
		fmt.Println("Cleared messages")
		return err
	},
}

var logCmd = &cobra.Command{
	Use:                   "log",
	DisableFlagsInUseLine: true,
	GroupID:               "log",
	Short:                 "log message(s)",
	Args:                  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 1 {
			message, err := logger.NewMessage(args[0])
			if err != nil {
				return err
			}
			if err := cliScopedApp.Logger().Log(*message); err != nil {
				return err
			}
		} else {
			_, err := cliScopedApp.WithinTransaction(func(t *app.TransactionScoped) (interface{}, error) {
				for _, arg := range args {
					message, err := logger.NewMessage(arg)
					if err != nil {
						return nil, err
					}
					if err := t.Log(*message); err != nil {
						return nil, err
					}
				}
				return nil, nil
			})
			if err != nil {
				return err
			}
		}
		fmt.Printf("Logged %d message(s)\n", len(args))
		return nil
	},
}

var cliApp *app.App
var cliScopedApp *app.ActionScoped

func main() {
	db, err := sqlite.OpenFile("./data.sqlite")
	if err != nil {
		log.Fatalf("opening database: %s", err)
	}

	defer db.Close()
	options := app.NewOptions(db)
	cliApp, err = app.NewApp(options)
	if err != nil {
		log.Fatalf("creating app: %s", err)
	}

	cliScopedApp = cliApp.Action("cli: ")

	rootCmd.AddGroup(&cobra.Group{
		ID:    "log",
		Title: "Log",
	})

	rootCmd.AddGroup(&cobra.Group{
		ID:    "management",
		Title: "Management",
	})

	rootCmd.AddCommand(insertCmd, listCmd, clearCmd, logCmd)
	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	err = cliApp.Shutdown()
	if err != nil {
		log.Fatalf("shutting down app: %s", err)
	}
}
