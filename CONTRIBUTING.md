
# Contributing Guide

Welcome to the **E-Commerce Platform** project.

This repository is intentionally built to mirror professional backend engineering practices. Every change should maintain code quality, readability, and production readiness.

---

# Project Goals

The project aims to:

* Demonstrate production-grade Go engineering.
* Follow clean architecture principles.
* Maintain a clean Git history.
* Serve as both a learning resource and a portfolio project.
* Remain deployable after every merge.

---

# Development Workflow

Every change follows the same lifecycle.

```text
Issue / Feature

↓

Feature Branch

↓

Implementation

↓

Tests

↓

Code Review

↓

Merge

↓

Delete Branch
```

Never develop directly on `main`.

---

# Branch Naming

Use descriptive branch names.

Examples:

```
feature/user-service-bootstrap

feature/postgres-integration

feature/jwt-authentication

feature/kafka-producer

feature/order-service

bugfix/user-validation

refactor/logger

docs/api-documentation
```

---

# Commit Messages

Use Conventional Commits.

Examples:

```
feat(user-service): bootstrap HTTP server

feat(auth): implement JWT authentication

fix(config): validate server port

refactor(repository): simplify query builder

test(handler): add health endpoint tests

docs: update architecture guide

chore(ci): add golangci-lint workflow
```

---

# Pull Request Requirements

Every Pull Request should include:

* Objective
* Summary of changes
* Testing performed
* Breaking changes (if any)
* Future improvements (optional)

---

# Pull Request Checklist

Before opening a Pull Request verify:

* [ ] Project builds successfully.
* [ ] All tests pass.
* [ ] No unnecessary code remains.
* [ ] Documentation updated if required.
* [ ] Commit history is clean.
* [ ] No debug statements left in the code.

---

# Coding Standards

## General

Prefer:

* Small packages.
* Small functions.
* Clear names.
* Explicit dependencies.
* Constructor injection.
* Context propagation.

Avoid:

* Global mutable state.
* Hidden dependencies.
* Over-engineering.
* Premature optimization.
* Premature abstraction.

---

# Error Handling

Errors should:

* Include useful context.
* Wrap lower-level errors when appropriate.
* Never expose database implementation details to API clients.

Prefer:

```go
return fmt.Errorf("create user: %w", err)
```

instead of:

```go
return err
```

---

# Logging

Use structured logging.

Example:

```go
logger.Info(
    "user created",
    "user_id", id,
    "email", email,
)
```

Avoid:

```go
log.Println("User created", id)
```

---

# Testing

Every production feature should include appropriate tests.

Testing hierarchy:

* Unit Tests
* Integration Tests
* End-to-End Tests
* Benchmarks (when performance matters)

Tests should be deterministic and independent.

---

# Repository Principles

The repository should always be:

* Buildable.
* Testable.
* Reviewable.
* Deployable.

No Pull Request should knowingly leave the repository in a broken state.

---

# AI Collaboration

AI assistants are expected to:

* Respect `AGENTS.md`.
* Follow `PROJECT_GUIDE.md`.
* Review `docs/DECISIONS.md` before proposing architectural changes.
* Implement one complete feature per Pull Request.
* Avoid speculative abstractions.
* Explain major design decisions and trade-offs.

---

# Code Review Expectations

Reviewers should consider:

* Correctness
* Readability
* Maintainability
* Testability
* Performance (when relevant)
* Security implications
* Operational impact
* Simplicity

The goal is not only to make the code work but to ensure it remains understandable and maintainable over time.

---

# Definition of Done

A feature is complete when:

* Code compiles.
* Tests pass.
* Documentation is updated where needed.
* Pull Request is reviewable.
* Quality checks succeed.
* The application remains runnable.
