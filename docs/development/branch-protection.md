# OpenDesk — Branch Protection

This guide describes the intended protection for the `main` branch in the OpenDesk GitHub repository. It supports the [branching strategy](branching-strategy.md) and the [CI pipeline](ci.md).

## Purpose

`main` is the integration branch. Changes should enter it through reviewed pull requests, with automated checks passing before merge. The project currently has one maintainer, so independent approval cannot yet be mandatory. The maintainer remains responsible for reviewing the diff, CI results, security implications and documentation before merging.

## Ruleset

Open the repository's **Settings → Rules → Rulesets** page and select the **Protect main** branch ruleset.

The intended configuration is:

| Setting | Policy |
| --- | --- |
| Ruleset | `Protect main` |
| Enforcement | Active |
| Target | Default branch (`main`) |
| Changes to `main` | Require a pull request before merging |
| Required approving reviews | Zero for the current sole-maintainer arrangement |
| Required status checks | All four CI jobs listed below |
| Pull request conversations | Must be resolved before merge |
| Force pushes | Blocked |
| Branch deletion | Blocked |
| Routine bypass | None; restrict any administrative bypass |
| Merge method | Prefer squash merges under the approved branching strategy |

**Important:** GitHub settings are the source of truth. Editing this document does not change repository rules. Inspect the saved ruleset to confirm each listed rule and any bypass setting, including whether repository administrators are covered. Availability and enforcement of rules may depend on the repository's visibility and GitHub plan.

## Required checks

The required check names must match the jobs produced by [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml):

1. `Backend Checks`
2. `Frontend Checks`
3. `PostgreSQL Integration Tests`
4. `Browser & Accessibility Tests`

Where supported, configure **GitHub Actions** as the expected source for each check. Review the checks if workflow job names change: a renamed required check can leave pull requests blocked or cause incorrect protections. The workflow runs for pull requests targeting `main` and pushes to `main`.

The current policy does not require a branch to be up to date with the latest `main` before merge; this can be revisited as contributor activity grows. CI checks validate automated coverage, not every possible defect.

## Verification procedure

Use a small documentation-only pull request to confirm that the ruleset behaves as intended:

1. Create a feature branch from the latest `main` and make a non-destructive documentation change.
2. Open a pull request targeting `main`.
3. Verify GitHub blocks merging while required checks are still pending and enables merging after all four checks pass.
4. If practical, test an intentionally failing change on the **feature branch only**, confirm it blocks merging, then revert the change and verify that the checks recover. Do not push an intentionally failing change to `main`.
5. Resolve any test conversations and confirm the resolved state permits merging.
6. Merge via the approved squash-merge method and verify the merged workflow runs on `main`.

Do not test deletion or force-push protection by attempting destructive operations against `main`.

## Single-maintainer review and future contributors

GitHub does not permit authors to approve their own pull requests. Until an independent reviewer is available, requiring zero approving reviews allows the sole maintainer to merge once automated checks and conversation resolution requirements are met. The maintainer must still conduct a documented self-review; AI feedback is advisory and does not count as independent approval.

When trustworthy contributors or maintainers become available, assess enabling mandatory independent approvals, review dismissal when new commits are pushed, and CODEOWNERS requirements for sensitive files. Avoid granting broad bypass permissions solely to make routine contributions easier.

## Troubleshooting

| Problem | Check |
| --- | --- |
| A required check never appears | Confirm that the PR targets `main`, the workflow includes `pull_request`, and the required check name exactly matches the job. |
| Merge is blocked after tests pass | Look for unresolved conversations, missing checks, pending evaluations, or an out-of-date required check name. |
| Ruleset appears active but merges are not restricted | Inspect ruleset target, bypass actors, repository visibility/plan, and enforcement mode. |
| New contributor cannot merge | Verify the contributor's repository permissions and whether the required review policy has changed. |

## Maintenance

Update this guide whenever the ruleset, required CI checks, merge strategy or review policy changes. Treat ruleset changes as security-sensitive repository administration work and verify their effect with a representative pull request.
