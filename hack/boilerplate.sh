#!/usr/bin/env bash
set -euo pipefail

# Add boilerplate to all go files
find . -type f -name "*.go" | while read -r file; do
    if ! grep -q "Licensed under the Apache License" "$file"; then
        cat hack/boilerplate.go.txt "$file" > "$file.new"
        mv "$file.new" "$file"
    fi
done

