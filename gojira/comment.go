package main

import (
	"errors"
	"fmt"
	"strings"

	jira "github.com/andygrunwald/go-jira"
	"github.com/urfave/cli"
)

func CommentCommand() cli.Command {
	return cli.Command{
		Name:  "comment",
		Usage: "post a comment to issues",
		Flags: []cli.Flag{
			cli.StringFlag{Name: "issue, i"},
			cli.StringFlag{Name: "jql, j"},
			cli.StringFlag{Name: "comment, c"},
		},
		Action: func(c *cli.Context) error {
			issueKey := strings.TrimSpace(c.String("issue"))
			jql := strings.TrimSpace(c.String("jql"))
			body := c.String("comment")
			if (issueKey == "") == (jql == "") {
				return errors.New("exactly one of --issue or --jql is required")
			}
			if strings.TrimSpace(body) == "" {
				return errors.New("--comment is required")
			}

			client, err := NewClient()
			if err != nil {
				return err
			}

			var issues []jira.Issue
			if jql != "" {
				issues, err = client.SearchAll(jql)
			} else {
				var issue *jira.Issue
				issue, err = client.Issue(issueKey)
				if err == nil {
					issues = append(issues, *issue)
				}
			}
			if err != nil {
				return fmt.Errorf("failed to find issues: %v", err)
			}
			if len(issues) == 0 {
				fmt.Fprintln(c.App.Writer, "No issues matched.")
				return nil
			}

			for _, issue := range issues {
				if err := client.AddComment(issue.Key, body); err != nil {
					return fmt.Errorf("failed to post comment to %s: %v", issue.Key, err)
				}
				fmt.Fprintf(c.App.Writer, "Comment posted to %s\n", issue.Key)
			}
			return nil
		},
	}
}
