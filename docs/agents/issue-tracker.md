# Issue Tracker

Issues for this repository are tracked in **GitHub Issues**.

- Repository: `kubendorphin/midware-manage-platform`
- Use the `gh` CLI to create, update, and query issues
- PRs as a request surface: **disabled** (only issues in the triage queue)

## Creating issues

When a skill needs to create an issue:

```bash
gh issue create --title "..." --body "..." --label "..."
```

## Querying issues

```bash
gh issue list --state open
gh issue view <number>
```

## Updating issues

```bash
gh issue edit <number> --add-label "..." --remove-label "..."
gh issue comment <number> --body "..."
gh issue close <number>
```
