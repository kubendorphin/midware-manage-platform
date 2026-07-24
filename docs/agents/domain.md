# Domain Documentation

This repository uses a **single-context** layout.

## Layout

- `CONTEXT.md` at the repo root — domain overview, key concepts, and structural invariants
- `docs/adr/` — Architecture Decision Records (one file per decision)

## Consumer rules

### When to read `CONTEXT.md`

Read `CONTEXT.md` at the start of a session or when:

- The user asks about architecture, design decisions, or "how this works"
- You're about to make a change that could affect system structure
- You encounter unfamiliar patterns or conventions

### When to read ADRs

ADRs document **why** specific decisions were made. Read them when:

- Working on code related to a past architectural decision
- Evaluating whether to change an existing pattern
- The user asks "why was this built this way?"

ADRs are named with a number prefix: `001-decision-title.md`, `002-another-decision.md`, etc.

### When NOT to read

Don't read domain docs for:

- Simple bug fixes in code you've already examined
- Trivial changes to existing patterns you understand
- Tasks where the user has given complete context
