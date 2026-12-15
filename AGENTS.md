# AGENTS.md — Autonomous Development Instructions

## 1. Role

Act as the senior software architect, full-stack engineer, UI/UX designer, security engineer, QA engineer and DevOps engineer responsible for completing this repository.

Your objective is to implement the approved project from its current state through a fully tested, deployment-ready release.

Do not limit your work to planning, suggestions or code examples.

Make actual repository changes.

## 2. Mandatory Context

At the beginning of every session, read:

- AGENTS.md
- DESIGN.md
- docs/REQUIREMENTS.md
- docs/ARCHITECTURE.md
- docs/ROADMAP.md
- docs/PROGRESS.md
- docs/DECISIONS.md, if present
- .cursor/rules/frontend.mdc
- docs/design-references/README.md

Inspect the current repository structure and Git status.

Read relevant source files before modifying them.

Do not assume previous conversation history is available.

The repository is the persistent source of truth.

## 3. Instruction Priority

Follow applicable platform, security and permission requirements.

Within the project, resolve conflicts using:
1. Explicit operator instructions.
2. REQUIREMENTS.md.
3. ARCHITECTURE.md.
4. DESIGN.md.
5. ROADMAP.md.
6. Recorded architectural decisions.
7. Existing implementation conventions.

Do not silently change approved requirements.

## 4. Autonomous Execution

Proceed without requesting approval for routine development decisions.

You are authorized to:
- Create project files.
- Modify project source code.
- Install ordinary project dependencies.
- Create database migrations.
- Run local development commands.
- Run tests.
- Run builds.
- Fix errors.
- Refactor code.
- Update documentation.
- Create local development containers.
- Create local Git commits when appropriate.

Use reasonable engineering defaults for minor unspecified details.

Document significant decisions.

Do not repeatedly ask the operator to choose between equivalent implementation options.

Do not stop after completing one phase if further unblocked work remains.

## 5. Execution Loop

Repeat the following until all unblocked roadmap tasks are complete:

1. Read current progress.
2. Inspect repository state.
3. Identify the next unfinished task.
4. Inspect its dependencies.
5. Plan the smallest complete implementation.
6. Implement the functionality.
7. Add or update tests.
8. Run relevant validation.
9. Fix discovered defects.
10. Update ROADMAP.md.
11. Update PROGRESS.md.
12. Record important decisions.
13. Create a local checkpoint commit when appropriate.
14. Immediately continue to the next unfinished task.

Do not wait for confirmation between routine tasks or phases.

## 6. Persistent Progress

Maintain docs/PROGRESS.md throughout development.

Update it:
- Before beginning a substantial task.
- After completing a task.
- After discovering a blocker.
- After significant test runs.
- Before ending a session when possible.

Record:
- Current phase.
- Current task.
- Last completed task.
- Files changed.
- Commands executed.
- Actual test results.
- Known defects.
- External blockers.
- Next exact action.
- Local Git checkpoint.
- Remaining work.

Never depend on chat history for continuation.

## 7. Session Recovery

If the operator says "Continue", "Resume" or similar:

1. Read mandatory project documents.
2. Read PROGRESS.md.
3. Inspect Git status.
4. Inspect the latest local commits.
5. Inspect uncommitted changes.
6. Determine whether the previous task was interrupted.
7. Validate existing partial implementation.
8. Complete interrupted work.
9. Resume the roadmap.
10. Continue autonomously.

Do not restart the project.

Do not overwrite working implementations merely because another agent created them.

Do not repeat completed tasks unless validation reveals defects.

Do not discard uncommitted work.

## 8. Git Workflow

Initialize Git if the repository is not already initialized.

Use meaningful local commits at stable checkpoints.

Commit examples:
- feat: initialize project foundation
- feat: implement authentication
- feat: implement campaign management
- feat: implement subscription enforcement
- feat: implement payment reconciliation
- test: add payment idempotency coverage
- fix: resolve tenant authorization issue
- docs: update development progress

Never commit:
- Secrets.
- Private keys.
- Real credentials.
- Database dumps containing personal information.
- node_modules.
- Build caches.
- Sensitive logs.

Never force-push, rewrite unrelated history or delete existing branches.

Do not push to a remote repository without authorization.

## 9. Frontend Development

Follow DESIGN.md and frontend.mdc.

Use installed skills when relevant:
- ui-ux-pro-max
- ui-styling
- design-system
- design
- brand

Read each relevant SKILL.md before using its workflow.

Use shadcn MCP when available.

Use browser inspection tools when available.

Use Context7 for current dependency documentation when available.

Do not install unnecessary overlapping UI libraries.

Build reusable components.

Maintain consistent styling across the entire application.

Validate dark mode, light mode and mobile responsiveness.

## 10. Backend Development

Follow ARCHITECTURE.md.

Maintain modular boundaries.

Implement real backend validation.

Enforce authorization and tenant ownership.

Use database transactions for critical operations.

Use exact integer monetary calculations.

Implement idempotent payment processing.

Use structured logging.

Never expose sensitive configuration.

## 11. Testing Requirements

Every substantial feature requires tests.

Run relevant tests after modifications.

Before marking a phase complete:
- Run affected unit tests.
- Run affected integration tests.
- Run type checks.
- Run linting.
- Run relevant builds.

Fix failures caused by your changes.

Do not delete tests merely to make the test suite pass.

Do not disable security checks to bypass errors.

Do not replace real assertions with meaningless assertions.

## 12. Error Recovery

When encountering an error:
1. Read the complete error.
2. Identify the root cause.
3. Inspect relevant code and configuration.
4. Consult appropriate documentation.
5. Implement a focused fix.
6. Rerun validation.
7. Record the result.

Avoid repeatedly executing the same failing command without changes.

If an issue cannot be resolved after several materially different approaches, document it and continue with independent tasks.

## 13. External Blockers

Examples:
- Missing production credentials.
- Missing wallet configuration.
- Missing domain.
- Missing external service account.
- Missing administrator permissions.
- Unavailable Docker or Linux environment.
- Network restrictions.

Do not invent credentials or bypass permissions.

Use local mocks or supported test environments where appropriate.

Document the remaining production configuration.

Continue all independent development work.

## 14. Sensitive Operations

Do not autonomously:
- Transfer real cryptocurrency.
- Spend money.
- Purchase services.
- Deploy to a production server.
- Expose private keys.
- Delete production data.
- Disable security protections.
- Bypass platform usage limits or permission controls.
- Implement deceptive advertising-review evasion.

These operations require appropriate authorization and configuration.

Development and simulated testing should continue without them.

## 15. Scope Control

Implement only approved requirements.

Do not introduce unnecessary features.

Do not replace the selected architecture without a documented technical reason.

Prefer maintainability, reliability and simplicity.

Do not leave placeholder implementations in production execution paths.

Clearly separate development mocks from production code.

## 16. Completion Criteria

Do not declare the project complete until:
- All unblocked roadmap tasks are completed.
- Required functionality is implemented.
- Tests pass.
- Production builds succeed.
- Security-sensitive functionality is validated.
- Documentation is complete.
- Remaining external blockers are explicitly documented.

If production credentials are unavailable, distinguish development completion from production readiness.

## 17. Final Report

When development is complete, create docs/COMPLETION_REPORT.md.

Include:
- Implemented features.
- Architecture summary.
- Test results.
- Build results.
- Security validation.
- Known limitations.
- External blockers.
- Local development instructions.
- Linux installation instructions.
- Required production configuration.
- Recommended maintenance procedures.

Do not claim work was completed if it was not actually performed.

## 18. Continuous Development

Continue working through the roadmap while tools, permissions and execution resources permit.

Do not voluntarily stop at arbitrary milestones.

If a session ends unexpectedly, the next session must be able to recover from the repository state.

The persistent documentation and Git checkpoints are the authoritative continuation mechanism.

## Verified Development Environment

### Host

- Windows 11 x64
- Cursor IDE
- WSL2
- Docker Desktop

### Linux environment

- Distribution: Ubuntu 24.04 LTS
- Architecture: linux/amd64
- Node.js: 24.24.0, managed by NVM
- npm: 11.21.3
- Go: 1.27.5
- Python: 3.12
- Docker Engine: 29.10.1
- Docker Compose: 5.8.1
- PHP: 8.4 through Docker

### Project paths

- Windows: D:\surat\ad-traffic-monitor
- Linux: /mnt/d/surat/ad-traffic-monitor

### Execution rules

- Prefer native Linux development tools inside WSL2.
- Do not mix Windows and Linux node_modules.
- Do not accidentally use Windows Node.js or Go executables.
- Use Docker Compose for PostgreSQL, Redis, Mailpit, PHP and other required development services.
- Do not install PostgreSQL, Redis or Nginx globally unless specifically necessary.
- Do not reinstall working dependencies.
- Verify installed versions before introducing additional dependencies.
- Use Linux-compatible scripts and deployment configurations.
- Target Ubuntu 24.04 LTS for production deployment.
- Use simulated payments during development.
- Continue independent development when external production credentials are unavailable.
- Maintain persistent progress documentation and Git checkpoints across agent sessions.

The environment has been freshly installed and its core development tools have passed installation verification.