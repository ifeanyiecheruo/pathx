# Repository conventions

- **Linear history, no merge commits.** Rebase onto `main` instead of merging it in.
- **Work on a branch**, not directly on `main`.
- **Commit messages tell the story of why the change exists.** In a short sentence or two, say what problem it solves and what behaviour it introduces or removes. Avoid bulleted lists of files changed; the diff already shows that.
- **Don't "clean up" code that looks over-engineered** until you've checked its comments and history. It may be a deliberate workaround.
- Create PRs as drafts; do not switch them to merge-ready unless explicitly instructed to; do not merge draft PRs
