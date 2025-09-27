#!/bin/bash

# Stop the Mini Redis cluster
# This script stops all running Mini Redis processes

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Stopping Mini Redis cluster...${NC}"

# Find and kill all mini-redis processes
PIDS=$(pgrep -f "mini-redis" || true)

if [ -z "$PIDS" ]; then
  echo -e "${YELLOW}No Mini Redis processes found.${NC}"
else
  echo -e "${YELLOW}Found Mini Redis processes: $PIDS${NC}"
  echo "$PIDS" | xargs kill -TERM
  sleep 2
  
  # Force kill if still running
  REMAINING=$(pgrep -f "mini-redis" || true)
  if [ ! -z "$REMAINING" ]; then
    echo -e "${RED}Force killing remaining processes: $REMAINING${NC}"
    echo "$REMAINING" | xargs kill -KILL
  fi
fi

echo -e "${GREEN}Cluster stopped successfully!${NC}"
