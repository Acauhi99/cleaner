# Docker Cleaner

CLI tool in Go to scan and clean unused Docker resources.

## What it does

Docker Cleaner analyzes Docker containers, images, volumes, and networks to identify unused resources and allows you to remove them safely and interactively.

## How it works

The scanner connects to the Docker daemon via socket and:
1. Lists all resources (containers, images, volumes, networks)
2. Identifies which ones are in use through cross-references
3. Classifies unused resources by risk level
4. Allows interactive removal with safety confirmations

## Installation

### Requirements
- Go 1.25+
- Docker installed and running
- Linux, macOS or WSL2

### Automatic installation
```bash
git clone <repository-url>
cd docker-cleaner
./install.sh
```

### Manual installation
```bash
make build
sudo make install
```

## Usage

### Scan resources
```bash
gocleaner
```

### Interactive cleanup
```bash
gocleaner clean
```

### Useful options
```bash
# Simulate without executing
gocleaner clean --dry-run

# Filter by age
gocleaner clean --older-than 30d

# Exclude patterns
gocleaner clean --exclude "prod-*"

# JSON output
gocleaner --format json

# Auto-confirm (for scripts)
gocleaner clean --yes
```

### Available flags

**Global:**
- `--format` - Output format (text|json)
- `--quiet` - Silent mode
- `--only` - Scan only one type (containers|images|volumes|networks)

**Clean:**
- `--dry-run` - Simulate without executing
- `--older-than` - Filter by age (e.g., 30d, 24h)
- `--exclude` - Exclusion patterns
- `--yes` - Auto-confirm

## Development

```bash
make build    # Compile
make test     # Run tests
make lint     # Run linter
make deps     # Update dependencies
make help     # See all commands
```

## License

MIT
