# Bitrise Gojira Step

Automate Jira ticket management based on [Gojira](https://github.com/junkpiano/gojira/)
This provides post CI job task to cleanup/organize jira tickets

## How to use this Step

Add the following values as secrets in the Bitrise Secrets tab:

- `JIRA_BASE_URL` (for example, `https://jira.example.com/jira`; include the Jira context path)
- `JIRA_API_TOKEN` (a Jira Data Center personal access token)

Jira Data Center PAT authentication uses the `Authorization: Bearer <token>` header. Atlassian documents PAT support for Jira Core and Jira Software 8.14+, and Jira Service Management 4.15+.

This step includes Linux and macOS amd64 Gojira packages under `gojira/dist/` and uses the matching local package at runtime.

And add this step as following,

```yaml
- git::https://github.com/hermanliang/bitrise-step-gojira@2.0.0:
  title: JIRA automation
  inputs:
  - jira_base_url: "$JIRA_BASE_URL"
  - jira_api_token: "$JIRA_API_TOKEN"
  - content: |-
    #!/usr/bin/env bash

    # gojira transition --jql "jql" --action transition_id --comment "updated by bot"
    # gojira assignee --jql "jql" --reporter
    # gojira comment --issue PROJ-123 --comment "Build completed"
    # gojira comment --jql "project = PROJ AND status = Open" --comment "Build completed"
```

You can also input information on bitrise workflow console.

`gojira comment` posts a comment without changing the issue status. Supply exactly one of `--issue` (`-i`) or `--jql` (`-j`), and the comment with `--comment` (`-c`). JQL results are fetched across all pages before posting. If posting fails, the command exits with an error and stops; comments already posted remain on their issues.

### gojira command locations

- `${PWD}/gojira` (created when that path is available)
- `/usr/local/bin/gojira` (system wide)

Use `gojira` from `PATH`. You can also use `./gojira` when the current-directory path was available.
