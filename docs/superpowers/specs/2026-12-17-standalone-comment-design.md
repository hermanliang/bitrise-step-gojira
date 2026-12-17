# Standalone Jira comment command

## Intent

Add a Gojira command that posts a comment without performing a transition. It supports both one issue and JQL-selected issues, including use from the Bitrise step.

## Approaches

- **Chosen: `gojira comment`** calls Jira's add-comment API through the existing go-jira client. It exposes a simple command consistent with the existing CLI. The request contains only the comment body because the library's `AddComment` method serializes unwanted empty fields ([upstream issue 694](https://github.com/andygrunwald/go-jira/issues/694)).
- **Alternative: `gojira update --payload`** sends an issue update payload. It uses an existing command but requires callers to construct Jira-specific JSON for a common operation.

## Command behavior

```bash
gojira comment --issue PROJ-123 --comment "Build completed"
gojira comment --jql 'project = PROJ AND status = Open' --comment "Build completed"
```

- Accept `--issue` (`-i`) or `--jql` (`-j`), exactly one of them, and require nonblank `--comment` (`-c`). Send the supplied comment text unchanged, including newlines.
- Reuse `JIRA_BASE_URL` and `JIRA_API_TOKEN` and the existing Jira Data Center bearer authentication.
- For JQL, fetch all result pages before posting. If lookup fails, send no comments. If there are no matching issues, exit successfully and report that none matched.
- Post once per returned issue. Report each successful issue. On the first posting failure, report the issue and error, stop, and exit nonzero. Earlier comments remain posted; no automatic retry or rollback is performed.
- Invalid arguments, authentication failures, lookup failures, and posting failures must produce a nonzero process exit status so Bitrise can detect them. Ensure the CLI entry point propagates command errors.

## Delivery and boundaries

Register the command, document both forms in the README, and rebuild the Linux and macOS amd64 packages used by the Bitrise step. Keep existing transition and other command behavior intact. Editing or deleting comments and changing their visibility are outside this design.

Acceptance covers single-issue and paginated JQL posting, no matches, argument validation, lookup errors, and partial posting failures, including exit status and the actual request body.
