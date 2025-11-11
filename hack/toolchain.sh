#!/usr/bin/env bash
set -euo pipefail

echo "Installing developer toolchain..."

# Install golangci-lint
if ! command -v golangci-lint &> /dev/null; then
    echo "Installing golangci-lint..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
fi

# Install ko for building images
if ! command -v ko &> /dev/null; then
    echo "Installing ko..."
    go install github.com/google/ko@latest
fi

echo "Toolchain installation complete!"

