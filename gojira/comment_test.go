package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestCommentCLIHelper(t *testing.T) {
	if os.Getenv("GOJIRA_COMMENT_TEST_HELPER") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"gojira"}, os.Args[i+1:]...)
			main()
			os.Exit(0)
		}
	}
	os.Exit(2)
}

func runComment(t *testing.T, baseURL, token string, args ...string) (string, int) {
	t.Helper()
	arguments := append([]string{"-test.run=^TestCommentCLIHelper$", "--", "comment"}, args...)
	command := exec.Command(os.Args[0], arguments...)
	command.Env = append(os.Environ(), "GOJIRA_COMMENT_TEST_HELPER=1", "JIRA_BASE_URL="+baseURL, "JIRA_API_TOKEN="+token)
	output, err := command.CombinedOutput()
	if err == nil {
		return string(output), 0
	}
	if exit, ok := err.(*exec.ExitError); ok {
		return string(output), exit.ExitCode()
	}
	t.Fatal(err)
	return "", -1
}

func TestCommentSingleIssue(t *testing.T) {
	const body = "First line\nSecond \"quoted\" line"
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /jira/rest/api/2/issue/PROJ-123":
			fmt.Fprint(w, `{"id":"123","key":"PROJ-123"}`)
		case "POST /jira/rest/api/2/issue/PROJ-123/comment":
			var payload map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode comment: %v", err)
			}
			if want := map[string]interface{}{"body": body}; !reflect.DeepEqual(payload, want) {
				t.Errorf("comment payload = %#v, want %#v", payload, want)
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":"1"}`)
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	defer server.Close()
	output, code := runComment(t, server.URL+"/jira", "test-token", "--issue", "PROJ-123", "--comment", body)
	if code != 0 || !strings.Contains(output, "PROJ-123") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"GET /jira/rest/api/2/issue/PROJ-123", "POST /jira/rest/api/2/issue/PROJ-123/comment"}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
}

func TestCommentJQLPagesBeforePosting(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/jira/rest/api/2/search" {
			if r.URL.Query().Get("jql") != "project = PROJ" {
				t.Errorf("JQL = %q", r.URL.Query().Get("jql"))
			}
			start := r.URL.Query().Get("startAt")
			requests = append(requests, "search:"+start)
			switch start {
			case "":
				fmt.Fprint(w, `{"startAt":0,"maxResults":1,"total":2,"issues":[{"key":"PROJ-1"}]}`)
			case "1":
				fmt.Fprint(w, `{"startAt":1,"maxResults":1,"total":2,"issues":[{"key":"PROJ-2"}]}`)
			default:
				http.Error(w, "unexpected page", http.StatusBadRequest)
			}
			return
		}
		requests = append(requests, r.Method+" "+r.URL.Path)
		if r.Method != http.MethodPost || (r.URL.Path != "/jira/rest/api/2/issue/PROJ-1/comment" && r.URL.Path != "/jira/rest/api/2/issue/PROJ-2/comment") {
			http.Error(w, "unexpected request", http.StatusNotFound)
			return
		}
		var payload struct {
			Body string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Body != "Build complete" {
			t.Errorf("payload = %#v, error = %v", payload, err)
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":"1"}`)
	}))
	defer server.Close()
	output, code := runComment(t, server.URL+"/jira", "test-token", "--jql", "project = PROJ", "--comment", "Build complete")
	if code != 0 || !strings.Contains(output, "PROJ-1") || !strings.Contains(output, "PROJ-2") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"search:", "search:1", "POST /jira/rest/api/2/issue/PROJ-1/comment", "POST /jira/rest/api/2/issue/PROJ-2/comment"}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
}

func TestCommentSearchFailurePostsNothing(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/rest/api/2/search" && r.URL.Query().Get("startAt") == "" {
			fmt.Fprint(w, `{"startAt":0,"maxResults":1,"total":2,"issues":[{"key":"PROJ-1"}]}`)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"errorMessages":["search failed"]}`)
	}))
	defer server.Close()
	output, code := runComment(t, server.URL, "test-token", "--jql", "project = PROJ", "--comment", "hello")
	if code == 0 || !strings.Contains(output, "search failed") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"GET /rest/api/2/search", "GET /rest/api/2/search"}; !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
}

func TestCommentPostFailureStopsBatch(t *testing.T) {
	var mu sync.Mutex
	var posts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/rest/api/2/search" {
			fmt.Fprint(w, `{"startAt":0,"maxResults":50,"total":3,"issues":[{"key":"PROJ-1"},{"key":"PROJ-2"},{"key":"PROJ-3"}]}`)
			return
		}
		posts = append(posts, r.URL.Path)
		if strings.Contains(r.URL.Path, "PROJ-2") {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"errorMessages":["permission denied"]}`)
			return
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":"1"}`)
	}))
	defer server.Close()
	output, code := runComment(t, server.URL, "test-token", "--jql", "project = PROJ", "--comment", "hello")
	if code == 0 || !strings.Contains(output, "PROJ-1") || !strings.Contains(output, "PROJ-2") || !strings.Contains(output, "permission denied") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"/rest/api/2/issue/PROJ-1/comment", "/rest/api/2/issue/PROJ-2/comment"}; !reflect.DeepEqual(posts, want) {
		t.Fatalf("posts = %v, want %v", posts, want)
	}
}

func TestCommentNoMatches(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/rest/api/2/search" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"startAt":0,"maxResults":50,"total":0,"issues":[]}`)
	}))
	defer server.Close()
	output, code := runComment(t, server.URL, "test-token", "--jql", "project = NONE", "--comment", "hello")
	if code != 0 || !strings.Contains(strings.ToLower(output), "no") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
}

func TestCommentInvalidArguments(t *testing.T) {
	cases := [][]string{
		{"--comment", "hello"},
		{"--issue", "PROJ-1"},
		{"--issue", "PROJ-1", "--comment", "  \n "},
		{"--issue", "PROJ-1", "--jql", "project = PROJ", "--comment", "hello"},
	}
	for _, args := range cases {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			output, code := runComment(t, "http://example.invalid", "test-token", args...)
			if code == 0 || output == "" {
				t.Fatalf("exit = %d, output = %q", code, output)
			}
		})
	}
}

func TestCommentIssueLookupAndConfigurationFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("unexpected method %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"errorMessages":["issue unavailable"]}`)
	}))
	defer server.Close()
	output, code := runComment(t, server.URL, "test-token", "--issue", "PROJ-1", "--comment", "hello")
	if code == 0 || !strings.Contains(output, "issue unavailable") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
	output, code = runComment(t, server.URL, "", "--issue", "PROJ-1", "--comment", "hello")
	if code == 0 || !strings.Contains(output, "JIRA_API_TOKEN") {
		t.Fatalf("exit = %d, output = %q", code, output)
	}
}
