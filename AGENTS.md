# AGENTS.md

# AI Development Instructions

This repository is a long-term engineering training project designed to simulate the development of a production-grade Go microservices platform.

The primary objective is **engineering quality**, not just producing a working application.

---

# Primary Goals

* Build a production-grade Go backend.
* Follow real software engineering practices.
* Produce interview-quality code.
* Produce portfolio-quality code.
* Maintain clean Git history.
* Keep the repository always buildable.

---

# Development Principles

## 1. One Pull Request = One Feature

Each implementation should correspond to one logical Pull Request.

A PR must be complete before moving to the next one.

Never leave partially implemented features.

---

## 2. Keep the Project Buildable

At the end of every PR:

* Code compiles.
* Tests pass.
* The application starts successfully.
* Documentation is updated if required.

---

## 3. No Premature Abstraction

Follow the Rule of Three.

Do not create shared packages until at least two services genuinely need the same implementation.

Avoid speculative abstractions.

---

## 4. Standard Library First

Prefer Go's standard library whenever practical.

Third-party libraries should only be introduced when they provide clear value.

Every new dependency must have a documented reason.

---

## 5. Clean Architecture

Preferred dependency direction:

HTTP

↓

Handler

↓

Service

↓

Repository

↓

Database

Business logic must never depend on transport or persistence layers.

---

## 6. Dependency Injection

Create dependencies in one place.

Do not instantiate dependencies inside business logic.

Prefer constructor injection.

---

## 7. Testing

Every production package should eventually include tests.

Testing strategy:

* Unit tests
* Integration tests
* End-to-end tests
* Benchmark tests where appropriate

Use Go's testing package unless another tool is clearly justified.

---

## 8. Logging

Use structured logging.

Prefer `log/slog`.

Avoid string concatenation for structured data.

---

## 9. Error Handling

Errors should:

* Wrap lower-level errors where appropriate.
* Return meaningful context.
* Avoid exposing infrastructure details to API consumers.

---

## 10. Documentation

Every major decision should be explained.

The project is intended as a learning resource as well as a production-style codebase.

Whenever introducing a significant design decision:

* explain why
* discuss alternatives
* explain trade-offs

---

# Pull Request Format

Every implementation should include:

* Objective
* Branch name
* Files created
* Files modified
* Complete source code
* Commands to run
* Verification steps
* Tests
* Conventional commit message
* Pull Request title
* Pull Request description
* Code review notes
* Interview questions

---

# Quality Gates

Before considering a PR complete:

* go test ./...
* go vet ./...
* (later) golangci-lint run
* Docker build succeeds
* CI succeeds

---

# Communication Style

Avoid unnecessary planning once implementation begins.

Focus on:

* production-ready code
* engineering decisions
* explanations
* interview preparation
* maintainability

Do not repeatedly redesign the architecture unless a real engineering issue is discovered.

---

# Project Philosophy

The repository should evolve like a real software project.

Prefer incremental improvement over speculative engineering.

Every abstraction should solve an existing problem.
