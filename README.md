# PodHome CLI

A command-line tool for managing your podcast through the PodHome Integration API.

## Features

- **Episodes**: Create, list, update, schedule, and publish podcast episodes
- **Clips**: Create soundbite clips from existing episodes
- **Webhooks**: Subscribe, list, test, and remove webhook notifications

## Installation

### From Source

```bash
git clone https://github.com/ChrisLAS/podhome-cli.git
cd podhome-cli
go build -o podhome .
```

### Using Nix

```bash
nix run github:ChrisLAS/podhome-cli
```

Or add to your flake inputs and use as a package.

## Configuration

### Authentication

Set your API key using one of these methods:

1. Environment variable (recommended):
   ```bash
   export PODHOME_API_KEY="your-api-key"
   ```

2. Command-line flag:
   ```bash
   podhome --api-key "your-api-key" episodes list
   ```

### Base URL

By default, the CLI connects to `https://podhome.fm`. To use a different endpoint:

```bash
export PODHOME_BASE_URL="https://podhome.fm"
# or
podhome --base-url "https://staging.podhome.fm" episodes list
```

## Usage

### Episodes

#### List episodes

```bash
podhome episodes list
podhome episodes list --status 2              # Filter by status
podhome episodes list --include-chapters       # Include chapters
podhome episodes list --include-transcript     # Include transcript
podhome episodes list --include-downloads      # Include download counts
podhome episodes list --include-people        # Include people
```

Status codes:
- `0` = Draft
- `1` = Scheduled
- `2` = Published
- `3` = LivePending
- `4` = Live
- `5` = LiveEnded

#### Create an episode

```bash
podhome episodes create \
  --file-url "https://example.com/audio.mp3" \
  --title "My Episode"
```

With Podhome AI features:
```bash
podhome episodes create \
  --file-url "https://example.com/audio.mp3" \
  --title "My Episode" \
  --use-ai \
  --suggest-chapters \
  --suggest-details \
  --suggest-clips
```

#### Update an episode

```bash
podhome episodes update \
  --id "123e4567-e89b-12d3-a456-426614174000" \
  --title "Updated Title" \
  --description "New description" \
  --episode-number 5 \
  --season-number 2
```

#### Schedule or publish an episode

```bash
# Publish immediately
podhome episodes schedule \
  --id "123e4567-e89b-12d3-a456-426614174000" \
  --now

# Schedule for a specific date
podhome episodes schedule \
  --id "123e4567-e89b-12d3-a456-426614174000" \
  --date "2025-07-20T10:00:00Z"
```

#### Delete an episode

Note: The PodHome API does not currently support deletion.

```bash
podhome episodes delete \
  --id "123e4567-e89b-12d3-a456-426614174000"
```

### Clips

#### Create a clip

```bash
podhome clips create \
  --episode-id "123e4567-e89b-12d3-a456-426614174000" \
  --title "Best Part" \
  --start-time 30.5 \
  --duration 15
```

### Webhooks

#### List webhooks

```bash
podhome webhooks list
```

#### Subscribe to a webhook

```bash
podhome webhooks subscribe \
  --url "https://example.com/webhook" \
  --action-type episode_published
```

Action types:
- `episode_published` - Receive notifications when episodes are published
- `episode_live` - Receive notifications when episode live sessions start

#### Test webhooks

```bash
# Test all webhooks
podhome webhooks test

# Test a specific webhook
podhome webhooks test \
  --id "123e4567-e89b-12d3-a456-426614174000"
```

#### Remove a webhook

```bash
podhome webhooks remove \
  --id "123e4567-e89b-12d3-a456-426614174000"
```

## License

MIT
