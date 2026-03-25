# Project Context

## Purpose
A defense-grade sensor fusion dashboard built as a portfolio project to demonstrate real-time systems, multi-sensor data processing, and map-based visualization — targeting defense software engineer roles.

## Users / Audience
Portfolio reviewers and hiring managers at defense / government contractors. The UX should feel like a simplified military control panel.

## Current State
Greenfield — starting from scratch.

## Key Goals
1. Build a convincing real-time sensor fusion pipeline (simulator → queue → processing → DB → API → UI)
2. Implement sensor fusion logic with confidence scoring and Kalman filtering
3. Deliver a polished, defense-grade dashboard UI with live map, alerts, and event timeline

## Do Not
- Do not use mock/stub data in production code paths — use the simulator as the real data source
- Always write and run tests after completing any implementation task
- Keep `todo.md` (pending) and `done.md` (completed) up to date at project root after every task
- Do not add frontend libraries without considering bundle size impact
