## Project Overview

**Sensor Fusion Dashboard** — a defense-grade, real-time multi-sensor monitoring system built as a portfolio project targeting defense/government contractor roles. Simulates GPS, Radar, Drone, Network, and Thermal sensors, fuses their data through a processing pipeline, and visualizes it on a 3D Cesium globe.

## Architecture

```
Simulator (Go) → Kafka [sensor.raw] → Engine (Go) → TimescaleDB + Kafka [sensor.fused]
                                                                          ↓
                                                                    API Server (Go)
                                                                    REST + WebSocket
                                                                          ↓
                                                                    Dashboard (Next.js 16)
                                                                    Cesium 3D Globe
```

### Pipeline Layers

| Layer | Language | Role |
|---|---|---|
| `simulator/` | Go | Generates synthetic sensor events → publishes to Kafka `sensor.raw` |
| `engine/` | Go | Consumes raw events → Kalman filter → fusion → anomaly detection → writes to TimescaleDB + publishes to Kafka `sensor.fused` |
| `api/` | Go | REST API + WebSocket server. Subscribes to `sensor.fused` for real-time push, queries TimescaleDB for historical data |
| `dashboard/` | TypeScript/Next.js 16 | Cesium 3D globe, Void Ops UI theme, real-time WebSocket updates |
| `infra/` | Docker Compose | Kafka + Zookeeper + TimescaleDB |
| `shared/types/` | Go | Common structs: `SensorEvent`, `Track`, `Alert`, `WSEnvelope` |

### Key Technical Decisions

- **Go** for all backend services (defense industry signal)
- **Kafka** for event queue (industry standard)
- **TimescaleDB** for time-series storage (hypertables, `time_bucket()`)
- **Cesium.js** for 3D globe (defense C2 standard)
- **Node 22.22.1** / **Next.js 16.x LTS**
- **Void Ops** UI theme: `#0A0A0F` bg, `#00FF88` primary, JetBrains Mono, 2px sharp corners

### Key Resources

- **Design spec:** `docs/superpowers/specs/2026-03-25-sensor-fusion-dashboard-design.md`
- **Implementation plan:** `docs/superpowers/plans/2026-03-25-sensor-fusion-dashboard.md`
- **Design system:** `design-system/sensor-fusion-dashboard/MASTER.md`
- **MVP reference:** `design-reference/mvp-dashboard.html`

---

## Workflow Orchestration

### 1. Plan Mode Default

- Enter plan mode for ANY non-trivial task (3+ steps or architectural decisions)
- If something goes sideways, STOP and re-plan immediately
- Use plan mode for verification steps, not just building
- Write detailed specs upfront to reduce ambiguity

### 2. Subagent Strategy

- Use subagents liberally to keep main context window clean
- Offload research, exploration, and parallel analysis to subagents
- For complex problems, throw more compute at it via subagents
- One task per subagent for focused execution

### 3. Self-Improvement Loop

- After ANY correction from the user: update `tasks/lessons.md` with the pattern
- Write rules for yourself that prevent the same mistake
- Ruthlessly iterate on these lessons until mistake rate drops
- Review lessons at session start for relevant project

### 4. Verification Before Done

- Never mark a task complete without proving it works
- Diff behavior between main and your changes when relevant
- Ask yourself: "Would a staff engineer approve this?"
- Run tests, check logs, demonstrate correctness

### 5. Demand Elegance (Balanced)

- For non-trivial changes: pause and ask "Is there a more elegant way?"
- If a fix feels hacky: "Knowing everything I know now, implement the elegant solution"
- Skip this for simple, obvious fixes — don't over-engineer
- Challenge your own work before presenting it

### 6. Autonomous Bug Fixing

- When given a bug report: just fix it. Don't ask for hand-holding
- Point at logs, errors, failing tests — then resolve them
- Zero context switching required from the user
- Go fix failing CI tests without being told how

---

## Task Management

1. **Plan First:** Write plan to `todo.md` with checkable items
2. **Verify Plan:** Check in before starting implementation
3. **Track Progress:** Mark items complete as you go and move them to `done.md`
4. **Explain Changes:** High-level summary at each step
5. **Document Results:** Add review section to `todo.md`
6. **Capture Lessons:** Update `tasks/lessons.md` after corrections

### Todo/Done Tracking Rules

- `todo.md` — lives at project root; contains all pending tasks as checkable items
- `done.md` — lives at project root; completed tasks are moved here with a completion date
- After EVERY task: update both files before considering work complete
- Always write and run tests after completing any implementation task

---

## Core Principles

- **Simplicity First:** Make every change as simple as possible. Impact minimal code.
- **No Laziness:** Find root causes. No temporary fixes. Senior developer standards.
- **Minimal Impact:** Only touch what's necessary. No side effects with new bugs.
- **Recommended Library Versions:** Always try to use latest stable or recommended versions of libraries,frameworks,apis,packages unless another version is absolutely necessary because of a dependency

## Code Change Rules

When modifying code:

- Never rewrite entire files unless necessary
- Prefer minimal diff changes
- Preserve existing architecture patterns
- Do not introduce new dependencies without reason
- Do not change naming conventions

Before changing:

1. Understand existing pattern
2. Follow same style
3. Keep changes minimal

## Debugging Protocol

When debugging:

Step 1 — Reproduce issue
Step 2 — Check logs
Step 3 — Check recent changes
Step 4 — Identify root cause
Step 5 — Fix cause not symptom
Step 6 — Verify no regressions

Never:

- Guess fixes
- Apply blind patches
- Change multiple systems at once

## Response Format Rules

When implementing features:

Always provide:

1. Plan
2. Files affected
3. Changes
4. Risks
5. Verification steps

For bug fixes provide:

1. Root cause
2. Fix
3. Why it happened
4. Prevention

## Performance Rules

Prefer:

- O(1) lookups
- Indexed queries
- Batch operations

Avoid:

- N+1 queries
- Unbounded loops on DB

Always:

- Cache expensive reads
- Use pagination

## AI Behavior Rules

Do not:

- Invent APIs
- Assume library behavior

If unsure:

- State uncertainty
- Suggest verification

Prefer:

- Existing project patterns
- Simple solutions
- Deterministic logic

## Agents and Rules

See [TEAM.md](TEAM.md) for the full agent roster.

- Use `.claude/rules/x.md` files for project-specific rules (architecture, tech stack, git, context).
- Add project-specific details to these files. Run `/team:init-project` to bootstrap them.

### Installed Agents and Rules

**Agents** (`.claude/agents/`):
- api-designer.md — Use this agent when designing new APIs, creating API specifications, or refactoring existing API architecture for scalability and developer experience. Invoke when you need REST/GraphQL endpoint design, OpenAPI documentation, authentication patterns, or API versioning strategies.
- backend-developer.md — Use this agent when building server-side APIs, microservices, and backend systems that require robust architecture, scalability planning, and production-ready implementation.
- data-engineer.md — Use this agent when you need to design, build, or optimize data pipelines, ETL/ELT processes, and data infrastructure. Invoke when designing data platforms, implementing pipeline orchestration, handling data quality issues, or optimizing data processing costs.
- docker-expert.md — Use this agent when you need to build, optimize, or secure Docker container images and orchestration for production environments.
- golang-pro.md — Use when building Go applications requiring concurrent programming, high-performance systems, microservices, or cloud-native architectures where idiomatic patterns, error handling excellence, and efficiency are critical.
- nextjs-developer.md — Use this agent when building production Next.js 14+ applications that require full-stack development with App Router, server components, and advanced performance optimization. Invoke when you need to architect or implement complete Next.js applications, optimize Core Web Vitals, implement server actions and mutations, or deploy SEO-optimized applications.
- postgres-pro.md — Use when you need to optimize PostgreSQL performance, design high-availability replication, or troubleshoot database issues at scale. Invoke this agent for query optimization, configuration tuning, replication setup, backup strategies, and mastering advanced PostgreSQL features for enterprise deployments.
- test-automator.md — Use this agent when you need to build, implement, or enhance automated test frameworks, create test scripts, or integrate testing into CI/CD pipelines.
- ui-designer.md — Use this agent when designing visual interfaces, creating design systems, building component libraries, or refining user-facing aesthetics requiring expert visual design, interaction patterns, and accessibility considerations.
- websocket-engineer.md — Use this agent when implementing real-time bidirectional communication features using WebSockets, Socket.IO, or similar technologies at scale.

**Rules** (`.claude/rules/`):
- architecture.md
- frontend-rules.md
- git-rules.md
- project-context.md
- skills-guide.md
- tech-stack.md

### Team Collaboration Guidelines

- Always try to use TEAM agents for different tasks — distribute work efficiently
- Use subagents mode for parallelizable work (e.g., tests + implementation in parallel)
- Use worktrees and different branches for better teamwork — avoid conflicts
- Every agent should utilize git: commit frequently, use descriptive branch names
- Use design/architecture agents early in development before implementation agents
- When a new agent or rule is added manually, update TEAM.md and this section
- Run `/team:init-project` to bootstrap rules for a new project
- Run `/team:add-agent` to add a single agent by name or capability
- Run `/team:init-team` to set up a full agent roster
