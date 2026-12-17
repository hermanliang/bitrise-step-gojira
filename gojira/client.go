package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	jira "github.com/andygrunwald/go-jira"
)

type Client struct {
	engine *jira.Client
}

type bearerTokenTransport struct {
	token string
	next  http.RoundTripper
}

func (t bearerTokenTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	next := t.next
	if next == nil {
		next = http.DefaultTransport
	}

	requestWithToken := request.Clone(request.Context())
	requestWithToken.Header = request.Header.Clone()
	requestWithToken.Header.Set("Authorization", "Bearer "+t.token)

	return next.RoundTrip(requestWithToken)
}

func NewClient() (*Client, error) {
	base := os.Getenv("JIRA_BASE_URL")
	token := os.Getenv("JIRA_API_TOKEN")
	if base == "" {
		return nil, errors.New("JIRA_BASE_URL is required")
	}
	if token == "" {
		return nil, errors.New("JIRA_API_TOKEN is required")
	}

	transport := bearerTokenTransport{token: token}
	jiraClient, err := jira.NewClient(&http.Client{Transport: transport}, base)

	if err != nil {
		return nil, err
	}

	c := &Client{
		engine: jiraClient,
	}

	return c, nil
}

func (c *Client) Search(jql string) (*[]jira.Issue, error) {
	issues, _, err := c.engine.Issue.Search(jql, nil)

	if err != nil {
		return nil, err
	}

	return &issues, nil
}

func (c *Client) SearchAll(jql string) ([]jira.Issue, error) {
	var issues []jira.Issue
	err := c.engine.Issue.SearchPages(jql, nil, func(issue jira.Issue) error {
		issues = append(issues, issue)
		return nil
	})
	return issues, err
}

func (c *Client) Issue(issueKey string) (*jira.Issue, error) {
	issue, _, err := c.engine.Issue.Get(issueKey, nil)
	return issue, err
}

func (c *Client) AddComment(issueKey, body string) error {
	payload := struct {
		Body string `json:"body"`
	}{Body: body}
	request, err := c.engine.NewRequest(http.MethodPost, fmt.Sprintf("rest/api/2/issue/%s/comment", issueKey), payload)
	if err != nil {
		return err
	}
	response, err := c.engine.Do(request, nil)
	if err != nil {
		return jira.NewJiraError(response, err)
	}
	_ = response.Body.Close()
	return nil
}

func (c *Client) UpdateIssue(issueKey string, data map[string]interface{}) error {
	_, err := c.engine.Issue.UpdateIssue(issueKey, data)
	return err
}

func (c *Client) Transitions(issueKey string) (*[]jira.Transition, error) {
	t, _, err := c.engine.Issue.GetTransitions(issueKey)
	return &t, err
}

func (c *Client) DoTransition(issueKey, transitionID string) error {
	_, err := c.engine.Issue.DoTransition(issueKey, transitionID)
	return err
}

func (c *Client) DoTransitionWithPayload(issueKey, transitionID string, comment string) error {
	payload := jira.CreateTransitionPayload{
		Update: jira.TransitionPayloadUpdate{
			Comment: []jira.TransitionPayloadComment{
				{
					Add: jira.TransitionPayloadCommentBody{
						Body: comment,
					},
				},
			},
		},
		Transition: jira.TransitionPayload{
			ID: transitionID,
		},
	}
	_, err := c.engine.Issue.DoTransitionWithPayload(issueKey, payload)
	return err
}

func (c *Client) UpdateAssignee(issueKey string, userName *string) error {
	var err error
	if userName != nil {
		user := jira.User{Name: *userName}
		_, err = c.engine.Issue.UpdateAssignee(issueKey, &user)
	} else {
		_, err = c.engine.Issue.UpdateAssignee(issueKey, nil)
	}
	return err
}
