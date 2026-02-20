# Podhome-CLI

## Overview

Build a Go-based CLI tool that wraps the Podhome Integration API. The tool should allow users to manage episodes, clips, and webhooks from the terminal on nix systems. It will be distributed via a Nix flake.

---

+ Your working directory is: /home/chrisf/zzProjects/Lore/podhome-cli
+ Build the project there.

## Roles & Responsibilities

**Lore** owns this project end to end. Lore will:
- Create the GitHub repository for this project
- Create and maintain all beads to track work, progress, and state throughout the build
- Update Chris on progress as beads are completed or status changes

**Data** is responsible for implementation. 
- Review Tasks for Data below.
- Review podhome-integration-api.json


---

## Bead Structure

Lore should create the following beads and update them as work progresses:

1. **Repo Setup** — Lore creates the GitHub repository and shares the remote URL with Data
2. **Project Scaffold** — Data initializes the Go module, sets up the `cobra` CLI structure, and commits the skeleton
3. **Auth & Config** — Implement API key config (env var or config file) and the `X-API-KEY` header on all requests
4. **Episodes Commands** — Implement `list`, `create`, `update`, `schedule`, `publish`, and `delete` subcommands under an `episodes` command group
5. **Clips Command** — Implement a `clips create` subcommand
6. **Webhooks Commands** — Implement `list`, `subscribe`, `test`, and `remove` subcommands under a `webhooks` command group
7. **Nix Flake** — Add a `flake.nix` using `buildGoModule` so the tool can be installed on nix systems
8. **README** — Data writes the README covering what the tool does, all commands and flags, auth setup, and Nix install instructions
9. **Final Push** — Data commits all remaining work and pushes everything to the repo; Lore confirms and updates Chris

---

## Technical Requirements

**Language:** Go

**CLI framework:** `cobra`

**HTTP:** Standard library only (`net/http`, `encoding/json`) — no third-party HTTP clients

**Auth:** API key passed via `X-API-KEY` header. Key should be readable from a `PODHOME_API_KEY` environment variable, with an optional `--api-key` flag as an override.

**Base URL:** Should be configurable via a `PODHOME_BASE_URL` environment variable, defaulting to `https://podhome.fm`

**Episode status codes** should be mapped to human-readable labels in all output: `0=Draft`, `1=Scheduled`, `2=Published`, `3=LivePending`, `4=Live`, `5=LiveEnded`

---

## API Reference

The full OpenAPI spec is available at `podhome-integration-api.json` and covers three endpoint groups: Episodes, Clips, and Webhooks. Data should use this as the source of truth for all request/response shapes.

---


# Tasks for Data

Build a complete, working Go CLI tool called `podhome` that wraps the Podhome Integration API. You are responsible for all code, the README, and pushing everything to the GitHub repo Lore has created. Check with Lore for the repo URL before starting.

---

## What to Build

A `cobra`-based CLI with three command groups:

**`podhome episodes`**
- `list` — fetch all episodes, with optional flags: `--status`, `--include-transcript`, `--include-chapters`, `--include-downloads`, `--include-people`
- `create` — create a new episode from a publicly accessible audio URL
- `update` — update episode metadata (title, description, episode number, season number, image URL)
- `schedule` — schedule an episode for a future publish date, or publish immediately with `--now`
- `delete` — delete an episode by ID

**`podhome clips`**
- `create` — create a clip from an episode, given an episode ID, start time, duration, and title

**`podhome webhooks`**
- `list` — list active webhook subscriptions
- `subscribe` — register a webhook for `episode_published` or `episode_live` events
- `test` — send a test payload to a webhook by ID (or all webhooks if no ID given)
- `remove` — delete a webhook subscription by ID

---

## Technical Constraints

- Go modules, `cobra` for CLI structure, standard library only for HTTP (`net/http`, `encoding/json`) — no third-party HTTP clients
- Auth via `X-API-KEY` header, read from `PODHOME_API_KEY` env var, overridable with a `--api-key` flag
- Base URL defaults to `https://podhome.fm`, overridable via `PODHOME_BASE_URL` env var
- Episode status codes must be rendered as human-readable strings in all output: `0=Draft`, `1=Scheduled`, `2=Published`, `3=LivePending`, `4=Live`, `5=LiveEnded`
- Include a `flake.nix` using `buildGoModule` for Nix installation

---

## README

Write a `README.md` that covers:
- What the tool does
- Nix flake installation instructions
- Auth setup
- A command reference with a usage example for every command
- A note that `episodes create` requires a publicly accessible audio URL — local files are not supported

---

## API Reference

Use `podhome-integration-api.json` as your source of truth for all endpoint paths, request bodies, and response shapes.

---

## Definition of Done

- All commands are implemented and functional
- `flake.nix` is present and valid
- `README.md` is complete
- Everything is committed and pushed to the repo Lore created
- Update aLore when done so she can mark the beads complete and update Chris


---

## Definition of Done

All beads are marked complete, all code is committed and pushed to the GitHub repo, and Chris has been updated by Lore.
