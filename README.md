# ANTHEIA

An intelligent personal styling and fashion recommendation system.

**Diploma topic:** Development of an Intelligent Recommendation System for Personal Image and Style Personalization Based on Image Analysis and User Preferences.

## Current status

The local prototype has a React frontend, a Go API and a Python AI Stylist backed by Ollama. The browser supports guest preferences, closet operations and a styling chat with optional clothing-photo analysis. Guest and closet data are stored in memory. The full outfit ranking engine and live retailer integration are planned.

## Problem and goal

Coordinating clothes, reusing a wardrobe and finding relevant products within a budget can take time. ANTHEIA aims to combine explicit preferences, personal closet items, product data and optional image-derived color signals into explainable complete outfits. The supplied four-interview study provides preliminary qualitative evidence; it does not establish population-wide demand or proven effectiveness.

Target users are people seeking everyday or occasion-based styling, wardrobe reuse and transparent shopping alternatives, including users who decline photographs or registration.

## Proposed MVP and features

- **Style DNA:** editable styles, preferred/disliked colors, sizes and region.
- **My Closet:** list, edit and remove personally owned garments.
- **Add Item:** manual garment entry with an optional item image.
- **AI Stylist:** occasion/budget requests, filtering, compatibility scoring and Top-K outfit ranking. The current local chat is implemented. Outfit ranking is planned.
- **Recommendation Results:** outfit roles, explanations, owned/purchase labels, prices and purchase subtotals.
- **My Shop:** product discovery, Product / Price comparison and attributable external retailer links.
- **Optional Photo Analysis:** consented image-quality checks and tentative, editable palette suggestions with uncertainty.
- Save/rate recommendations and cross-session account persistence are conditional planned features; adaptive learning is unproven.

The full recommendation journey must work without a portrait. Virtual try-on, exact body measurements, fit prediction, internal checkout and unrestricted live store scraping are outside the MVP.

## Runtime and repository structure

| Path | Role |
| --- | --- |
| `frontend/` | React, TypeScript and Vite client |
| `src/backend/` | Go API for guest sessions, preferences, wardrobe and stylist requests |
| `ai-service/assistant/` | Python adapter for the local Qwen and Qwen-VL models |
| `docs/` | Requirements, design and verification |
| `docs/assignment2/poc/` | Context-Aware Multimodal AI Stylist evaluation |

## Documentation

- [Documentation index](docs/README.md) and [source provenance](docs/source-register.md)
- [Requirements](docs/requirements/README.md) and [scope alignment](docs/requirements/scope-alignment.md)
- [Architecture](docs/architecture/overview.md), [ranking](docs/architecture/recommendation-logic.md) and [diagrams](docs/diagrams/README.md)
- [UX](docs/ux/README.md) and [verification plan](docs/verification/plan.md)
- [Work plan](docs/project-management/work-plan.md), [risks](docs/project-management/risks.md) and [supervisor feedback template](docs/project-management/supervisor-feedback.md)
- [Team handbook](docs-for-us/README.md)
- [Complete folder tree, file inventory and packaging checks](docs/project-management/deliverables.md)

## Setup

See the [PoC README](docs/assignment2/poc/README.md) for prerequisites, the Windows launcher, and reproduction commands.

## Team and coordination

| Role | Verified name |
| --- | --- |
| Team member 1 | [To be supplied] |
| Team member 2 | [To be supplied] |
| Additional members | [To be supplied if applicable] |
| Supervisor | [To be supplied] |

YouTrack project: [URL to be supplied]. No tracker tasks, authorship history or supervisor approvals are claimed. [Suggested future commit plan](docs/project-management/suggested-commits.md).
