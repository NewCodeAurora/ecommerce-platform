# PROJECT_GUIDE.md

# Production Go Microservices Project Guide

## Project Objective

Build a production-grade Go microservices platform from scratch while learning the engineering practices used in modern backend teams.

The project should prepare the developer for Senior Go Backend interviews while producing a portfolio-quality repository.

---

# Technology Stack

Language

* Go

Databases

* PostgreSQL

Messaging

* Kafka
* RabbitMQ

Caching

* Redis

Communication

* REST
* gRPC

Containers

* Docker

Orchestration

* Kubernetes

Cloud

* AWS
* Azure (fundamentals and deployment)

Observability

* Prometheus
* Grafana
* OpenTelemetry

CI/CD

* GitHub Actions

---

# Engineering Goals

The project should demonstrate:

* Clean Architecture
* SOLID principles
* Dependency Injection
* Repository Pattern
* Event-driven communication
* Secure APIs
* JWT Authentication
* Authorization
* Production logging
* Health checks
* Graceful shutdown
* Database migrations
* High test coverage
* CI/CD
* Cloud deployment

---

# Repository Workflow

Development happens one Pull Request at a time.

Each PR must:

1. Solve one problem.
2. Compile successfully.
3. Include tests where appropriate.
4. Be independently reviewable.
5. Keep the application runnable.

---

# Git Workflow

Create a feature branch.

Implement.

Run:

* go test ./...
* go vet ./...

Commit.

Push.

Open Pull Request.

Merge.

Delete feature branch.

Repeat.

---

# Initial Development Order

1. Repository foundation
2. Runnable User Service
3. Configuration
4. Structured logging
5. Graceful shutdown
6. Health endpoints
7. PostgreSQL integration
8. User CRUD
9. Authentication
10. gRPC
11. Kafka
12. RabbitMQ
13. Redis
14. Product Service
15. Order Service
16. Inventory Service
17. Notification Service
18. API Gateway
19. Kubernetes
20. CI/CD
21. Observability
22. AWS deployment
23. Azure deployment

The exact order may evolve if implementation reveals a better sequence, but changes should be deliberate and documented.

---

# Coding Standards

* Small packages.
* Small functions.
* Constructor injection.
* Context propagation.
* Strong error handling.
* Structured logging.
* No global mutable state.
* Prefer composition over inheritance.
* Keep interfaces close to where they are consumed.

---

# Testing Strategy

The project will include:

* Unit Tests
* Integration Tests
* End-to-End Tests
* Benchmark Tests
* Race Detection
* Coverage Reporting

CI should eventually fail if quality gates are not met.

---

# Documentation Strategy

Every major feature should explain:

* What it does.
* Why it exists.
* Alternatives considered.
* Trade-offs.
* Interview questions.
* Production considerations.

---

# Current Status

Repository Foundation: Complete

Engineering Standards: Complete

Implementation: In Progress

Current Feature:

Bootstrap User Service

---

# Definition of Done

A feature is complete only when:

* Code compiles.
* Tests pass.
* Documentation is updated if required.
* Feature is reviewable.
* Conventional commit created.
* Pull Request description prepared.

---

# Long-Term Vision

By the end of the project the repository should resemble a production engineering codebase rather than a tutorial.

It should demonstrate not only technical implementation but also engineering discipline, maintainability, documentation quality, testing practices, and operational readiness.
