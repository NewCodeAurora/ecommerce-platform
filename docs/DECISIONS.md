
# Architecture Decision Log (ADR)

This document records significant engineering decisions made throughout the project.

Its purpose is to explain **what was decided**, **why it was decided**, **alternatives considered**, and **the trade-offs**.

Keeping these decisions documented makes the project easier to understand for future contributors and provides consistent context for AI assistants working on the repository.

---

# ADR-001 — Standard Library First

**Status:** Accepted

## Decision

Prefer Go's standard library wherever practical.

Examples:

* `net/http`
* `http.ServeMux`
* `log/slog`
* `context`
* `testing`

Introduce third-party libraries only when they provide clear engineering value.

## Rationale

The standard library is:

* Well maintained.
* Stable.
* Well documented.
* Widely understood by Go developers.
* Sufficient for many production systems.

Using the standard library also demonstrates a stronger understanding of Go fundamentals during interviews.

## Alternatives

* Gin
* Chi
* Fiber
* Echo

These frameworks may be introduced later if the project reaches requirements that justify them.

## Consequences

### Positive

* Fewer dependencies.
* Easier upgrades.
* Better understanding of Go internals.

### Negative

* Some features require more manual implementation.

---

# ADR-002 — One Pull Request, One Feature

**Status:** Accepted

## Decision

Each Pull Request should implement one complete feature.

Examples:

* Configuration
* PostgreSQL Integration
* JWT Authentication
* Kafka Publisher

Do not combine unrelated work into the same PR.

## Rationale

Small Pull Requests are:

* Easier to review.
* Easier to test.
* Easier to revert.
* Easier to understand.

They also produce a cleaner Git history.

---

# ADR-003 — Buildable After Every PR

**Status:** Accepted

## Decision

The repository must remain buildable after every merged Pull Request.

Required checks include:

* Code compiles.
* Unit tests pass.
* Application starts successfully.

Additional quality gates such as linting and CI checks will be introduced as the project evolves.

## Rationale

Long-lived broken branches slow development and complicate debugging.

Maintaining a healthy main branch mirrors professional engineering practices.

---

# ADR-004 — Incremental Development

**Status:** Accepted

## Decision

Implement only what is required for the current feature.

Avoid placeholder packages, speculative abstractions, and code that has no immediate consumer.

## Rationale

Following the YAGNI ("You Aren't Gonna Need It") principle keeps the codebase focused and easier to maintain.

Shared components should emerge from real duplication rather than prediction.

---

# ADR-005 — Dependency Injection

**Status:** Accepted

## Decision

Dependencies should be created at the application boundary and passed into components through constructors.

Example:

Application

↓

Repository

↓

Service

↓

Handler

## Rationale

Constructor injection:

* Improves testability.
* Makes dependencies explicit.
* Reduces hidden coupling.
* Simplifies mocking and replacement.

---

# ADR-006 — Testing Strategy

**Status:** Accepted

## Decision

The project will include multiple testing levels.

* Unit Tests
* Integration Tests
* End-to-End Tests
* Benchmark Tests
* Race Detection

The appropriate level depends on the feature being implemented.

## Rationale

No single testing approach is sufficient.

A balanced testing strategy provides confidence while keeping feedback cycles fast.

---

# ADR-007 — Documentation Is Part of the Code

**Status:** Accepted

## Decision

Every significant engineering decision should be documented.

Documentation includes:

* Design rationale
* Trade-offs
* Operational considerations
* Interview discussion points where appropriate

## Rationale

Well-documented systems are easier to maintain, review, and extend.

This project is also intended as a long-term learning resource.

---

# ADR Template

Use the following template for future decisions.

---

## ADR-XXX — Decision Title

**Status:** Proposed | Accepted | Deprecated | Superseded

### Decision

Describe the decision.

### Context

Why was the decision needed?

### Alternatives Considered

* Option A
* Option B
* Option C

### Rationale

Why was this option selected?

### Consequences

#### Positive

* Benefit 1
* Benefit 2

#### Negative

* Cost 1
* Cost 2

### Review Date

Review if the assumptions behind this decision change.
