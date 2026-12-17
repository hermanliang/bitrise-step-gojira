# Standalone Jira Comment Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan. Steps use checkbox syntax for tracking.

**Goal:** Post a Jira comment independently for one issue or every issue matched by JQL.

**Architecture:** Register a `comment` command using the existing Jira client. Collect all JQL pages before posting, then call Jira's add-comment API for each issue with a body-only payload. Propagate failures through the CLI exit status.

**Tech Stack:** Go, urfave/cli v1, go-jira v1.15.1, Bash, zip.

**Spec:** `docs/superpowers/specs/2026-12-17-standalone-comment-design.md`

## Global Constraints

- Preserve comment text and existing bearer authentication; support Jira base URLs with context paths.
- Keep existing command behavior apart from propagating returned CLI errors.
- Package both Linux and macOS amd64 binaries for the Bitrise step.

## Review Focus

- Multiline and quoted comments: test exact request body and authorization.
- JQL pagination: test all pages are collected before the first post.
- A later JQL page failing: test no comment is posted.
- A posting failure after success: test earlier success remains and later issues are skipped.
- Invalid flags and Jira errors: test nonzero process exit and useful error output.

### Task 1: Implement and verify the command

**Files:** Create `gojira/comment.go` and `gojira/comment_test.go`; modify `gojira/app.go` and `gojira/client.go`.

**Interfaces:** Add `CommentCommand() cli.Command`, `(*Client).AddComment(issueKey, body string) error`, and `(*Client).SearchAll(jql string) ([]jira.Issue, error)`.

- [ ] Add focused HTTP-backed CLI tests for single issue with multiline text, multi-page JQL, empty search, argument errors, lookup errors, and a partial posting failure. Assert paths, request bodies, ordering, output, and exit status where applicable.
- [ ] Run `go test ./... -run 'TestComment'` from `gojira`; confirm the new tests fail before implementation.
- [ ] Implement the command and client methods. Require exactly one selector and a nonblank comment; accumulate `SearchPages` results before posting. Stop on the first failed post, identifying the issue. Build the request with `NewRequest` and `Do`: go-jira's `AddComment` serializes empty author and visibility objects ([upstream issue 694](https://github.com/andygrunwald/go-jira/issues/694)).
- [ ] Register the command and ensure returned errors produce a nonzero process exit status. Run the focused tests again and confirm they pass.

### Task 2: Document and package

**Files:** Modify `README.md`, `gojira/dist/gojira-linux-amd64.zip`, and `gojira/dist/gojira-darwin-amd64.zip`.

- [ ] Document single-issue and JQL examples and the partial-failure behavior.
- [ ] Cross-compile amd64 binaries for Linux and macOS, and replace the binaries in the existing packages alongside `LICENSE`.
- [ ] Check the intended diff and archive contents; commit only the intended files and run `gitnexus analyze --index-only`.
