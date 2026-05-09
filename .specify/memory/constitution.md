<!--
SYNC IMPACT REPORT
==================
Version change: TEMPLATE (unversioned) → 1.0.0
Bump rationale: Initial ratification — first concrete content replaces the
unfilled template. MAJOR.MINOR.PATCH starts at 1.0.0 per versioning policy.

Modified principles:
- (none — first ratification)

Added sections:
- I. Spec-Driven Delivery (NON-NEGOTIABLE)
- II. Simplicity & YAGNI
- III. Test-First Discipline (NON-NEGOTIABLE)
- IV. Independently Deliverable Slices
- V. Observability & Diagnosability
- Quality Standards
- Development Workflow
- Governance

Removed sections:
- (none)

Templates requiring updates:
- ✅ .specify/templates/plan-template.md (Constitution Check section is
  generic placeholder; reviewed — gates resolve from this file at plan time,
  no edits required)
- ✅ .specify/templates/spec-template.md (mandatory sections already align
  with Principle I and IV; no edits required)
- ✅ .specify/templates/tasks-template.md (story-grouped, independently
  testable structure already aligns with Principle IV; tests-optional
  default contradicts Principle III but template explicitly defers to
  spec — acceptable, plan-time Constitution Check enforces)
- ✅ .claude/skills/speckit-constitution (this command — no edits required)
- ⚠ README.md (does not exist; no runtime guidance doc to sync)

Follow-up TODOs:
- (none)
-->

# Todo Constitution

## Core Principles

### I. Spec-Driven Delivery (NON-NEGOTIABLE)

Every feature MUST originate from a written specification under `specs/` before
implementation begins. The spec captures user value, acceptance scenarios, and
measurable success criteria — not implementation details. Code without a
corresponding spec MUST NOT be merged.

**Rationale**: Specs force intent to be explicit and reviewable, and they make
incremental delivery possible because each spec maps to a deployable slice.

### II. Simplicity & YAGNI

Solutions MUST start with the smallest design that satisfies the spec.
Speculative abstractions, configuration knobs, frameworks, and dependencies
introduced "for the future" are forbidden unless a current, written
requirement justifies them. Three repeated lines is preferable to a premature
abstraction.

**Rationale**: This is a small personal todo project. Complexity carries an
ongoing maintenance cost that almost always exceeds its hypothetical future
benefit.

### III. Test-First Discipline (NON-NEGOTIABLE)

Behaviour-bearing code MUST be accompanied by tests written before or
alongside the implementation. The Red → Green → Refactor cycle applies. Tests
MUST be runnable from a single command and MUST fail before the implementing
change is made. Pure type-check or lint passes do NOT satisfy this principle.

**Rationale**: Tests are the only evidence that a feature meets its spec and
the only safety net for refactors. Skipping tests defers debugging cost to the
worst possible moment.

### IV. Independently Deliverable Slices

Each user story in a spec MUST be independently testable and shippable as an
MVP increment. Story N MUST NOT require story N+1 to be present in order to
provide value. Plans and task lists MUST preserve this independence.

**Rationale**: Independent slices enable real incremental delivery,
demonstrable progress, and the option to stop at any priority boundary
without leaving the system in a half-built state.

### V. Observability & Diagnosability

Errors MUST surface with enough context (the failing input, the operation,
and the cause) for a developer to reproduce them without instrumentation.
Logs SHOULD be structured where a logging library is used, and human-readable
where it is not. Silent failure paths (swallowed exceptions, ignored return
values) are forbidden.

**Rationale**: When something breaks in a personal project, there is no
on-call rotation or APM stack to fall back on — the artefacts left behind by
the failure are the entire investigation surface.

## Quality Standards

- Linting and formatting tools MUST be configured at project setup and MUST
  run in CI (or in a pre-commit hook) before any merge.
- Dependencies MUST be pinned to specific versions in lockfiles. Adding a
  dependency requires explicit justification in the spec or plan.
- Public interfaces (CLI flags, HTTP endpoints, exported functions) MUST be
  documented at the point of declaration.
- Secrets MUST NOT be committed. Configuration MUST be loaded from
  environment variables or a gitignored local file.

## Development Workflow

- Feature work MUST follow the Spec Kit flow: `/speckit-specify` →
  optional `/speckit-clarify` → `/speckit-plan` → `/speckit-tasks` →
  `/speckit-implement`.
- The Constitution Check gate in `plan-template.md` MUST be evaluated against
  this file before Phase 0 research and re-evaluated after Phase 1 design.
  Violations MUST be either resolved or recorded with justification in the
  Complexity Tracking table.
- Every feature MUST be developed on a feature branch following the
  `###-feature-name` convention enforced by the Spec Kit git extension.
- Commits SHOULD be small and focused. The Spec Kit auto-commit hooks are
  the default mechanism for committing between phases.
- Pull requests (where used) MUST link the relevant spec and confirm that
  the Constitution Check has passed.

## Governance

This constitution supersedes ad-hoc development practices. Where another
document conflicts with this file, this file wins until amended.

**Amendment procedure**: Amendments MUST be made via `/speckit-constitution`,
which updates this file, the version, and the Sync Impact Report and
propagates changes to dependent templates. The amending change MUST be
committed in a single commit whose message references the new version.

**Versioning policy**: This document follows semantic versioning.
- **MAJOR**: A principle is removed or its meaning is reversed; a previously
  optional rule becomes mandatory in a way that invalidates existing work.
- **MINOR**: A new principle or section is added, or an existing principle
  is materially expanded.
- **PATCH**: Wording clarifications, typo fixes, formatting, and other
  non-semantic edits.

**Compliance review**: At the start of each new feature plan, the author
MUST read this file and explicitly confirm in the plan that the proposed
work complies with every principle, or record a justified exception.

**Version**: 1.0.0 | **Ratified**: 2026-05-09 | **Last Amended**: 2026-05-09
