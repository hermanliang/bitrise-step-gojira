package main

import (
	"fmt"
	"os"

	"github.com/urfave/cli"
)

func main() {
	app := cli.NewApp()
	app.Version = "0.2.6-pat.1"

	app.Commands = []cli.Command{
		IssuesCommand(),
		TransitionCommand(),
		AssigneeCommand(),
		UpdateIssueCommand(),
		CommentCommand(),
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
