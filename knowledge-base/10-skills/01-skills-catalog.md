# Skills Catalog

Status: Draft
Version: 0.1.0
Last updated: 2026-02-05

## Plugins

Plugins are comprehensive skill packages that bundle multiple related capabilities, tools, and knowledge bases into a single installable unit.

### Trail of Bits Static Code Analysis

A comprehensive static analysis toolkit that combines CodeQL, Semgrep, and SARIF parsing for security vulnerability detection. The skill enables security teams to identify vulnerabilities through deep interprocedural analysis, pattern-based scanning, and consolidated findings from multiple scanning tools.

[View on GitHub](https://github.com/trailofbits/skills/tree/main/plugins/static-analysis#static-analysis)

### Terraform Skill for Claude

A Claude Code skill providing comprehensive guidance on Terraform and OpenTofu infrastructure-as-code practices. It offers decision matrices for choosing between testing approaches, module development patterns, CI/CD workflow templates, and security scanning integration—drawing from production experience across 100+ real-world modules.

[View on GitHub](https://github.com/antonbabenko/terraform-skill#terraform-skill-for-claude)

### AWS Skills for Claude Code

Claude Code plugins extending AI capabilities for AWS development with specialized knowledge and MCP server integrations. The skills cover infrastructure as code (CDK), cost management, serverless architecture, AI agent deployment with Bedrock AgentCore, and CloudWatch-based operations monitoring.

[View on GitHub](https://github.com/zxkane/aws-skills#aws-skills-for-claude-code)

### Superpowers

A complete software development workflow framework built on composable skills that guides AI coding assistants through structured methodology. Rather than jumping straight to code generation, it enforces a design-plan-execute cycle with test-driven development, subagent-driven implementation, and built-in code review at each step.

[View on GitHub](https://github.com/obra/superpowers#superpowers)

---

## Python Development Skills

A comprehensive collection of Python-specific skills covering modern tooling, patterns, and best practices.

### Modern Python

Helps developers set up new Python projects using contemporary tooling including uv, ruff, ty, and pytest. It includes a PreToolUse hook that intercepts legacy commands like `pip install` and suggests modern `uv`-based equivalents.

[View on GitHub](https://github.com/trailofbits/skills/blob/main/plugins/modern-python/README.md#modern-python)

### Async Python Patterns

Provides comprehensive guidance for implementing asynchronous Python applications using asyncio and concurrent programming techniques. Covers event loops, coroutines, tasks, futures, and advanced patterns like producer-consumer architectures and rate limiting with semaphores.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/async-python-patterns/SKILL.md#async-python-patterns)

### Python Anti-Patterns Checklist

A reference guide for identifying and avoiding common mistakes in Python code across infrastructure, architecture, error handling, and testing. Each anti-pattern includes problematic code examples alongside corrected versions for code reviews and education.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-anti-patterns/SKILL.md#python-anti-patterns-checklist)

### Python Background Jobs & Task Queues

Enables developers to decouple long-running or unreliable work from request/response cycles using async task processing patterns. Covers queue management with Celery, RQ, and Dramatiq, plus job orchestration, retry logic, idempotency, and dead letter queues.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-background-jobs/SKILL.md#python-background-jobs--task-queues)

### Python Code Style & Documentation

Provides guidance on maintaining consistent, professional Python code through standardized formatting, naming conventions, and documentation practices. Emphasizes using ruff as a unified linter/formatter, Google-style docstrings, and 120-character line lengths.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-code-style/SKILL.md#python-code-style--documentation)

### Python Configuration Management

Addresses managing Python application configuration through environment variables and typed settings using Pydantic-based validation. Ensures the same codebase operates across different environments with fail-fast behavior for missing or invalid configuration.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-configuration/SKILL.md#python-configuration-management)

### Python Design Patterns

Teaches practical architecture guidance emphasizing KISS, single responsibility, composition over inheritance, and the rule of three. Focuses on building maintainable systems through layered architecture rather than traditional Gang of Four patterns.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-design-patterns/SKILL.md#python-design-patterns)

### Python Error Handling

Provides patterns for input validation, exception hierarchies, and partial failure handling in batch operations. Emphasizes fail-fast principles, meaningful exception design with context for debugging, and exception chaining to preserve error trails.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-error-handling/SKILL.md#python-error-handling)

### Python Observability

Provides patterns for instrumenting Python applications with structured logging, metrics collection, and distributed tracing. Covers the four golden signals (latency, traffic, errors, saturation), correlation IDs, and tools like structlog, Prometheus, and OpenTelemetry.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-observability/SKILL.md#python-observability)

### Python Packaging

Comprehensive guidance for creating, structuring, and distributing Python packages using modern tools and PEP standards. Covers project structure, pyproject.toml configuration, PyPI publishing, CLI entry points, and version management strategies.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-packaging/SKILL.md#python-packaging)

### Python Performance Optimization

A guide for identifying and resolving performance issues using cProfile, memory profilers, and line profilers. Covers 20+ optimization techniques from list comprehensions to async I/O, generator expressions, and database query optimization.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-performance-optimization/SKILL.md#python-performance-optimization)

### Python Project Structure & Module Architecture

Guides developers in designing well-organized Python projects with clear module boundaries and explicit public interfaces. Emphasizes module cohesion, flat hierarchies, and consistent conventions with both fundamental patterns and advanced domain-driven structures.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-project-structure/SKILL.md#python-project-structure--module-architecture)

### Python Resilience Patterns

Teaches how to build fault-tolerant Python applications using automatic retry mechanisms, exponential backoff, timeouts, and circuit breakers. Focuses on the tenacity library for production-grade implementations and distinguishing transient failures from permanent ones.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-resilience/SKILL.md#python-resilience-patterns)

### Python Resource Management

Provides guidance on managing resources deterministically using context managers for database connections, file handles, and network sockets. Covers both fundamental patterns (class-based and decorator-based) and advanced techniques for streaming and async context managers.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-resource-management/SKILL.md#python-resource-management)

### Python Testing Patterns

Helps developers implement robust testing strategies with pytest, fixtures, mocking, and test-driven development. Covers the AAA pattern, test isolation, parameterization, property-based testing with hypothesis, and async testing.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-testing-patterns/SKILL.md#python-testing-patterns)

### Python Type Safety

Enables developers to leverage Python's type system for catching errors during static analysis rather than runtime. Covers type annotations, generics, protocols for structural interfaces, and type narrowing techniques with mypy or pyright.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/python-type-safety/SKILL.md#python-type-safety)

### UV Package Manager

Helps developers master uv, an extremely fast Python package installer and resolver written in Rust that operates 10-100x faster than pip. Covers dependency management, virtual environments, Python version management, lockfiles, and migration from pip, Poetry, or pip-tools.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/python-development/skills/uv-package-manager/SKILL.md#uv-package-manager)

---

## Sentry Engineering Skills

Skills developed by Sentry for their engineering workflows, covering code review, commits, pull requests, and bug detection.

### Sentry Code Review

Enables comprehensive code reviews following Sentry's engineering standards across multiple dimensions including runtime errors, performance, security, and architectural alignment. Provides language-specific guidance for Python/Django and TypeScript/React with the philosophy that "the goal is risk reduction, not perfect code."

[View on GitHub](https://github.com/getsentry/skills/blob/main/plugins/sentry-skills/skills/code-review/SKILL.md#sentry-code-review)

### Sentry Commit Messages

Helps create commit messages following Sentry's conventions and the Conventional Commits standard with issue references. Defines specific commit types (feat, fix, ref, perf, docs, test, etc.) and supports linking to Sentry and Linear issues plus AI attribution via Co-Authored-By footers.

[View on GitHub](https://github.com/getsentry/skills/blob/main/plugins/sentry-skills/skills/commit/SKILL.md#sentry-commit-messages)

### Sentry Create Pull Request

Guides developers through creating pull requests following Sentry's engineering conventions with a structured four-step process. Enforces conventional commit title formats, emphasizes explaining motivation over summarizing code, and requires GitHub CLI authentication.

[View on GitHub](https://github.com/getsentry/skills/blob/main/plugins/sentry-skills/skills/create-pr/SKILL.md#create-pull-request)

### Sentry Iterate on PR Until CI Passes

Automates the feedback-fix-push-wait cycle for pull requests by continuously iterating until all CI checks pass and review feedback is addressed. Analyzes CI failure logs, categorizes review feedback using the LOGAF priority scale, and handles fixes systematically before committing and pushing.

[View on GitHub](https://github.com/getsentry/skills/blob/main/plugins/sentry-skills/skills/iterate-pr/SKILL.md#iterate-on-pr-until-ci-passes)

### Sentry Find Bugs

Analyzes code changes on the current branch to identify bugs, security vulnerabilities, and code quality issues using a structured five-phase methodology. Performs attack surface mapping, systematic security checklist evaluation, and verification against existing code context before reporting prioritized findings.

[View on GitHub](https://github.com/getsentry/skills/blob/main/plugins/sentry-skills/skills/find-bugs/SKILL.md#find-bugs)

---

## Code Review & Test-Driven Development Skills

Skills from the Superpowers framework focusing on test-driven development and code review workflows.

### Test-Driven Development (TDD)

Teaches the Red-Green-Refactor cycle where developers write a failing test first, implement minimal code to pass it, then improve code quality. Emphasizes observing tests fail before implementing solutions to ensure tests genuinely validate intended functionality rather than simply passing because code already exists.

[View on GitHub](https://github.com/obra/superpowers/blob/main/skills/test-driven-development/SKILL.md#test-driven-development-tdd)

### Requesting Code Review

Enables dispatching the superpowers:code-reviewer subagent to catch issues before they compound into larger problems with the principle "review early, review often." Provides a structured process for gathering commit SHAs and dispatching reviews at critical points including after tasks, major features, and before merging to main.

[View on GitHub](https://github.com/obra/superpowers/blob/main/skills/requesting-code-review/SKILL.md#requesting-code-review)

### Code Review Reception

Guides how to evaluate and respond to code review feedback with technical rigor rather than performative agreement or blind implementation. Emphasizes verifying feedback against the actual codebase, asking clarifying questions, and pushing back respectfully with technical reasoning when suggestions would break functionality.

[View on GitHub](https://github.com/obra/superpowers/blob/main/skills/receiving-code-review/SKILL.md#code-review-reception)

---

## Testing Skills

Skills for property-based testing and web application testing workflows.

### Property-Based Testing

A Claude Code plugin that proactively detects code patterns suited to property-based testing across multiple languages and frameworks. Identifies common patterns including serialization operations, parsing logic, data transformations, validation routines, custom collections, pure functions, and smart contracts in Solidity/Vyper.

[View on GitHub](https://github.com/trailofbits/skills/tree/main/plugins/property-based-testing#property-based-testing)

### Web Application Testing

A toolkit for interacting with and testing local web applications using Playwright for automated frontend verification. Enables browser automation, screenshot capture, console logging, and DOM inspection with patterns for both static HTML testing and dynamic web app testing using the reconnaissance-then-action pattern.

[View on GitHub](https://github.com/anthropics/skills/blob/main/skills/webapp-testing/SKILL.md#web-application-testing)

---

## Planning & Architecture Skills

Skills for persistent planning workflows and software architecture guidance.

### Planning with Files (Manus Style)

A Claude Code skill implementing persistent markdown-based planning using a three-file pattern (task_plan.md, findings.md, progress.md) inspired by Manus AI's context engineering approach. Addresses AI agent challenges like volatile memory and goal drift by treating the filesystem as extended working memory with automated hooks for file updates and session recovery.

[View on GitHub](https://github.com/OthmanAdi/planning-with-files#planning-with-files)

### Software Architecture Development

A guidance framework based on Clean Architecture and Domain-Driven Design principles for writing quality code and designing robust systems. Covers code style rules, best practices including library-first approach, anti-patterns to avoid, and code quality standards emphasizing proper error handling and separation of concerns.

[View on GitHub](https://github.com/NeoLabHQ/context-engineering-kit/blob/master/plugins/ddd/skills/software-architecture/SKILL.md#software-architecture-development-skill)

### Subagent-Driven Development

Enables teams to execute implementation plans efficiently by dispatching independent AI agents to handle separate tasks in parallel or sequence with quality gates. Creates a "fresh subagent per task" workflow with code review checkpoints after each task or batch, preventing context pollution while maintaining rapid iteration.

[View on GitHub](https://github.com/NeoLabHQ/context-engineering-kit/blob/master/plugins/sadd/skills/subagent-driven-development/SKILL.md#subagent-driven-development)

---

## Stripe Integration Skills

Skills for building and maintaining Stripe payment integrations.

### Stripe Best Practices

Guidance documentation for building integrations with Stripe's payment platform prioritizing modern APIs like Checkout Sessions and Payment Intents. Directs developers toward Stripe-hosted checkout, embedded Payment Element, and proper Stripe Connect implementation patterns while discouraging deprecated options like the Charges API.

[View on GitHub](https://github.com/stripe/ai/blob/main/skills/stripe-best-practices/SKILL.md)

### Upgrading Stripe Versions

A guide for navigating Stripe API version updates and SDK upgrades to ensure integrations stay current with best practices. Provides recommendations for using the latest API version and comprehensive guidance on modern integration patterns while steering away from deprecated endpoints.

[View on GitHub](https://github.com/stripe/ai/blob/main/skills/upgrade-stripe/SKILL.md#upgrading-stripe-versions)

### Stripe Integration

Implements Stripe payment processing for robust, PCI-compliant payment flows including checkout, subscriptions, and webhooks. Covers one-time payments, recurring billing systems, real-time event notifications, customer management, refund operations, and compliance standards for SaaS platforms and e-commerce applications.

[View on GitHub](https://github.com/wshobson/agents/blob/main/plugins/payment-processing/skills/stripe-integration/SKILL.md#stripe-integration)

---

## Utility Skills

General-purpose development skills for requirements clarification and skill creation.

### Ask Questions If Underspecified

Prevents wasted effort by prompting clarification before work begins when requests contain ambiguity or missing details. Presents 1-5 essential questions in an accessible format, pauses until answered, then restates confirmed requirements before beginning work to ensure alignment between user intent and assistant understanding.

[View on GitHub](https://github.com/trailofbits/skills/tree/main/plugins/ask-questions-if-underspecified#ask-questions-if-underspecified)

### Skill Creator

Provides guidance for creating effective skills that extend Claude's capabilities with specialized knowledge, workflows, and tool integrations. Guides users through a six-step process covering requirements gathering, content planning, skill structure initialization, development, packaging for distribution, and iteration based on feedback.

[View on GitHub](https://github.com/ComposioHQ/awesome-claude-skills/blob/master/skill-creator/SKILL.md#skill-creator)
