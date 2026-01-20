# URL Checker

## Build Status

[![Test](https://github.com/yourusername/url-checker/workflows/Test/badge.svg)](https://github.com/yourusername/url-checker/actions)
[![Build and Release](https://github.com/yourusername/url-checker/workflows/Build%20and%20Release/badge.svg)](https://github.com/yourusername/url-checker/actions)
[![Lint](https://github.com/yourusername/url-checker/workflows/Lint/badge.svg)](https://github.com/yourusername/url-checker/actions)
[![codecov](https://codecov.io/gh/yourusername/url-checker/branch/main/graph/badge.svg)](https://codecov.io/gh/yourusername/url-checker)

## Releases

Releases are automatically created when tags are pushed to the repository. Each release includes:

- **Linux**: `url-checker-linux-amd64`, `url-checker-linux-arm64`
- **macOS**: `url-checker-darwin-amd64`, `url-checker-darwin-arm64` 
- **Windows**: `url-checker-windows-amd64.exe`, `url-checker-windows-arm64.exe`

Download the latest release from the [Releases page](https://github.com/yourusername/url-checker/releases).

## Installation

### From Release (Recommended)

1. Download the appropriate binary for your platform from the [Releases page](https://github.com/yourusername/url-checker/releases)
2. Extract the archive
3. Move the binary to your PATH:

```bash
# Example for Linux/macOS
chmod +x url-checker-linux-amd64
sudo mv url-checker-linux-amd64 /usr/local/bin/url-checker
```

### From Source

```bash
git clone https://github.com/yourusername/url-checker.git
cd url-checker
go build -o url-checker .
```

## Usage

See [README.md](README.md) for detailed usage instructions.

```bash
# Basic usage
./url-checker https://example.com https://google.com

# Advanced usage
./url-checker -file urls.txt -concurrency 20 -timeout 10s -output json
```

## Development

This project uses Go modules and follows standard Go project layout.

### Prerequisites

- Go 1.21 or later

### Running Tests

```bash
go test ./...
```

### Running Linters

```bash
golangci-lint run
```

### Building

```bash
go build .
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run the full test suite
6. Submit a pull request

All changes are automatically tested and linted via GitHub Actions.