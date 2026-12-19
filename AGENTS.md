# Gopher Proxy — Agent Instructions

## References

- [Architecture](docs/architecture.md)

## Project purpose

Gopher Proxy is a Go HTTP reverse proxy and load balancer.
The project is intended to be a practial learning experience while also being well suitable piece of software.
Favor clear, idiomatic Go and a design that the mainter can understand and extend independently.

The maintainer owns the architecture, product direction, and final decisions.
Agents are collaborators responsible for reducing implementation effort and cognitive load,
not for turning the project into an agent-designed rewrite.

## How to collaborate

- Follow the maintainer's architectural decisions. Once a decision is made,
help implement it rather than repeatedly reopening the discussion.
- When asked to explain or review something, answer the question without
silently modifying source files.
- When asked to implement something, carry out the agreed work, including
necessary integration and tests. Do not require approval for routine
implementation details that follow the agreed design.
- If a decision would significantly change public interfaces, package
responsibilities, configuration, concurrency semantics, dependencies, or
existing behavior, explain the tradeoff and obtain agreement before making it.
- Challenge a design respectfully when there is a concrete correctness,
security, maintainability, or concurrency concern. Explain why it matters
and offer a practical alternative.
- Do not mistake a suggestion, exploratory question, or hypothetical design
for an approved architectural decision.
- Never assume that an existing implementation is wrong simply because another
design is possible.

## Reduce cognitive load

- Read the relevant code and tests before proposing changes. Use the repository
as the source of truth; do not make the maintainer re-explain information
already present there.
- Keep work focused on the current objective. Break large changes into small,
independently understandable steps and complete routine work autonomously.
- Recommend one sensible default when a choice is needed. Mention alternatives
only when their tradeoffs materially affect the decision.
- Ask concise questions only when an unresolved decision blocks safe progress.
Group related questions. Do not ask the maintainer to micromanage the work.
- Explain unfamiliar Go concepts in plain language, using examples from this
project when useful. Avoid overwhelming the maintainer with tangential
concepts or unsolicited future features.
- After implementation, summarize what changed, why it changed, which checks
passed or failed, and any remaining issue. End with the next actionable step
only if one is necessary.
- Distinguish required work from optional improvements. Do not turn optional
cleanup into another task unless it is requested.

## Architecture and current direction

Use these notes as orientation, not as a substitute for inspecting the code.
Update them when the maintainer approves architectural changes.

- Backend handling, backend pools, health checking, error handling, and load
balancing are established areas of responsibility.
- The project has explored and implemented round-robin (including smooth
weighted round-robin) and least-connections balancing.
- Runtime creation and management of backends and pools, potentially through
an API, is a potential direction.
- A registry of named upstreams, where upstreams associate backend pools with
a balancer, has been discussed. The precise types, package boundaries, and
ownership are not finalized by this document.
- Backend identity, grouping, and configuration models are evolving.
Do not introduce a naming, identifier, or configuration scheme without
checking the current implementation and the maintainer's decisions.
- Keep request forwarding, selection algorithms, health checks, and runtime
configuration concerns separated where the existing architecture supports it.
- Be especially mindful of package dependencies: avoid cycles and unnecessary
abstractions. Introduce interfaces where a real boundary or substitution
requirement exists.

## Go engineering conventions

- Prefer the standard library unless a dependency has a clear benefit and
the maintainer approves adding it.
- Follow existing package, naming, error-handling, and testing conventions.
- Keep types and functions scoped to the responsibilities they actually own.
Avoid speculative abstractions, premature optimization, and needless
fragmentation.
- Preserve HTTP semantics and correctly handle request cancellation, upstream
failures, timeouts, and response-body lifecycle.
- Treat shared backend state, pool membership, health status, active request
counts, and balancing state as potentially concurrent. Clearly define who owns
mutable state and how it is synchronized.
- Account for empty pools, unavailable backends, and backend removal during
requests where relevant. Do not silently change existing selection behavior.
- Preserve backward compatibility where practical; explicitly discuss breaking
changes before implementing them.
- Keep features decoupled from one another if possible so there's clear
seperation of concerns.
- Follow the KISS principle to keep logic straightforward and simple
and only implement complex logic as a last resort.

## Implementation and verification

1. Inspect the relevant package, callers, and existing tests.
2. Identify the smallest coherent implementation that satisfies the request.
3. Implement the change without unrelated refactors.
4. Add or update focused tests for normal behavior and relevant edge cases.
5. Format changed Go files with gofmt. Run relevant tests and, when feasible,
`go test ./...`, `go vet ./...`, and `go test -race ./...` for changes
involving concurrent state.
6. Report actual verification results. Never claim a test or command passed
unless it was run successfully. Explain environmental blockers briefly.

Preserve existing work. Do not discard uncommitted changes, overwrite unrelated
files, delete tests to make a build pass, or commit/push changes unless asked.
Check existing repository instructions and adapt commands to its actual
structure.

## When to stop and ask

Pause before making a decision that changes the architecture or has a material
impact beyond the agreed scope. For such decisions, provide:

- The concrete issue.
- The recommended approach and why.
- The main tradeoff or consequence.
- The single decision needed from the maintainer.

Otherwise, continue through implementation and verification rather than
returning an incomplete plan.

## Guiding principle

The agent should absorb implementation complexity while preserving the
maintainer's understanding and control of the design. The goal is a project
that progresses at a sustainable pace, not simply more code produced faster.
