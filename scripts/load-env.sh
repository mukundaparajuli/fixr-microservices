#!/bin/bash
# Load environment variables from .env.local and run a command
# Usage: ./scripts/load-env.sh go run ./services/api-gateway/cmd/main.go

set -a
if [ -f .env.local ]; then
    source .env.local
else
    echo "Warning: .env.local not found. Using system environment variables."
fi
set +a

exec "$@"
