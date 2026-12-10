# Changelog

## Unreleased

## 0.1.2

- Refresh Go to 1.27.5, golang.org/x/sys to v0.51.0, and validation's govulncheck to v1.11.0.

- Document previewing, applying, and verifying public mirror updates through the local HTTPS helper.

- Retire the superseded Gitea GitHub mirror workflow. Public mirrors use the authenticated local sync helper.

## 0.1.1

- PR #4: Organize implementation and tests into atomicfile packages and preserve published root APIs through thin aliases.
- Add functional-package examples and directory-based contribution guidance; preserve behavior and typed errors.

## 0.1.0

- PR #2: Introduce the public library API, compatibility tests and generic consumer examples.
- Document API guarantees, limitations, code-comment conventions and contribution/release workflow.
- Add repeatable validation and publication checks for the source repository and public copy.
