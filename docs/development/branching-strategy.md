# OpenDesk — Branching Strategy

**Status:** Accepted  
**Related issue:** #15

## 1. Purpose

Establish a consistent, lightweight Git workflow supporting collaboration, review, automated checks and stable releases.

## 2. Selected strategy

OpenDesk adopts GitHub Flow. `main` is the sole permanent branch and should remain buildable and suitable for release. Short-lived branches originate from an up-to-date `main` and return through pull requests. Git Flow introduces unnecessary permanent branches for the current project; trunk-based development is a reasonable alternative but GitHub Flow provides an explicit review workflow suitable for contributors.

## 3. Branch naming

Use `<type>/<issue-number>-<description>` with lowercase, hyphen-separated descriptions.

| Type | Example |
|---|---|
| feat | `feat/26-create-ticket` |
| fix | `fix/42-session-expiry` |
| docs | `docs/15-branching-strategy` |
| refactor | `refactor/35-auth-service` |
| test | `test/18-testing-setup` |
| chore | `chore/16-project-structure` |
| ci | `ci/19-github-actions` |
| perf | `perf/45-ticket-query` |

Create an issue before starting substantive work. Keep each branch focused on its associated issue.

## 4. Commits

Follow Conventional Commits: `type(scope): description`, with an optional scope. Use an imperative, concise description, an optional explanatory body and issue references where appropriate. Example:

```text
docs: establish branching strategy

Refs: #15
```

Use `!` or a `BREAKING CHANGE:` footer for breaking changes. Never commit credentials, private data or unnecessary generated files. Commit coherent changes rather than unrelated work.

## 5. Pull requests

1. Update local `main` and create a short-lived branch.
2. Implement the change and run applicable local checks.
3. Push the branch and open a pull request targeting `main`.
4. Describe the purpose, changes, validation performed, limitations and related issues. Use `Closes #15` when the merge genuinely completes that issue; otherwise use `Refs: #15`.
5. Review the diff, address feedback and resolve conversations.
6. Ensure required checks pass before merging. Until CI exists, record manual validation and any unavailable checks.

Draft pull requests may be used for unfinished work. Do not merge incomplete work as if it were finished.

## 6. Review expectations

Review correctness, scope, security, accessibility where relevant, tests, maintainability and documentation. The single maintainer must perform a self-review and record the outcome; GitHub does not permit authors to approve their own pull requests. AI-assisted review is advisory and does not constitute independent GitHub approval. Introduce mandatory independent review when eligible reviewers are available. Resolve review concerns before merging.

## 7. Merge strategy

Use squash and merge to retain one coherent commit per pull request on `main`. Ensure the resulting commit follows Conventional Commits and preserves issue references and relevant context. Squashing simplifies history but does not preserve individual branch commits on `main`. Avoid force-pushing or rewriting shared history. Update branches from `main` when necessary and resolve conflicts before merging.

## 8. Branch cleanup

Delete merged remote branches (automatically where configured). Switch to `main`, pull the merged changes, then delete the local branch. Git may refuse `git branch -d` after a squash merge because the original commits are not ancestors of `main`; verify the pull request was merged and no work remains before using `git branch -D`. Use `git fetch --prune` to remove stale remote-tracking references. Never delete unmerged work without confirming it is no longer required.

## 9. Versioning and releases

Use Semantic Versioning 2.0.0 and tags such as `v0.1.0`. During initial development, use `0.y.z`; the public API is not yet stable. After 1.0.0, increment MAJOR for incompatible public API changes, MINOR for backwards-compatible functionality and PATCH for backwards-compatible fixes. Pre-release identifiers such as `v0.1.0-alpha.1` may be used. Tag the validated release commit on `main`, publish release notes and do not move published tags. No release is implied by completing a setup ticket.

## 10. Enforcement

Follow the workflow voluntarily from issue #15. Issue #19 establishes CI and issue #20 configures branch protection, required checks and permitted merge methods. Once configured, direct pushes, force pushes and deletion of `main` are prohibited; restrict and document any emergency bypass. Do not claim automated enforcement before it is configured and verified.

## References

- [GitHub Flow](https://docs.github.com/en/get-started/using-github/github-flow)
- [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/)
- [Semantic Versioning 2.0.0](https://semver.org/)
