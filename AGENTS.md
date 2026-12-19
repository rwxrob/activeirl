# Agent instructions

Keep this project as agent-agnostic as possible.

## Rule: No direct commits to main

- Never commit directly to `main`. Every change, however small, goes on a branch and lands through a pull request.
- Branch names use a conventional prefix such as `feat/`, `fix/`, `docs/` or `chore/`.
- Always fetch the latest `main` before starting new work.
- Never push to `main`, force-push to `main`, or merge a PR without the owner's approval.
- The initial scaffold commit is the only exception, and it is already made.

## Rule: Commits

- Use conventional commits (`feat:`, `fix:`, `docs:`, `chore:`).
- Never add anything agent related to commit messages or co-authorship.

## Rule: Stream stability

Nothing in a deploy may restart OBS or any ingest process while a stream is live. Restarting `activeirld` itself is always fine. See the Nomad IRL `AGENTS.md` for the full reasoning.

## Rule: Secrets

Never commit tokens, passwords, config files or databases.

## Rule: Code style

- Run `gofmt` on all Go source after any change.
- No underscores or spaces in filenames. Use hyphens.
- No extensions on executable scripts.
- Single-line paragraphs in markdown, sentence case for titles.
