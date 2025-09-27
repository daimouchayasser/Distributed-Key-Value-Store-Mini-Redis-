#!/bin/bash

# Start a 3-node Mini Redis cluster
# This script starts 3 nodes in the background

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Starting Mini Redis 3-node cluster...${NC}"

# Create data directories
mkdir -p data/node1 data/node2 data/node3

# Build the application
echo -e "${YELLOW}Building Mini Redis...${NC}"
go build -o mini-redis

# Start Node 1 (Bootstrap)
echo -e "${YELLOW}Starting Node 1 (Bootstrap)...${NC}"
./mini-redis \
  --node-id=node1 \
  --bind=127.0.0.1:8080 \
  --api=127.0.0.1:8081 \
  --bootstrap=true \
  --data-dir=./data/node1 \
  --log-level=info \
  > logs/node1.log 2>&1 &

NODE1_PID=$!
echo "Node 1 PID: $NODE1_PID"

# Wait for node 1 to start
sleep 3

# Start Node 2
echo -e "${YELLOW}Starting Node 2...${NC}"
./mini-redis \
  --node-id=node2 \
  --bind=127.0.0.1:8082 \
  --api=127.0.0.1:8083 \
  --data-dir=./data/node2 \
  --peers=127.0.0.1:8080 \
  --log-level=info \
  > logs/node2.log 2>&1 &

NODE2_PID=$!
echo "Node 2 PID: $NODE2_PID"

# Wait for node 2 to start
sleep 3

# Start Node 3
echo -e "${YELLOW}Starting Node 3...${NC}"
./mini-redis \
  --node-id=node3 \
  --bind=127.0.0.1:8084 \
  --api=127.0.0.1:8085 \
  --data-dir=./data/node3 \
  --peers=127.0.0.1:8080,127.0.0.1:8082 \
  --log-level=info \
  > logs/node3.log 2>&1 &

NODE3_PID=$!
echo "Node 3 PID: $NODE3_PID"

# Wait for cluster to stabilize
echo -e "${YELLOW}Waiting for cluster to stabilize...${NC}"
sleep 5

# Check cluster health
echo -e "${GREEN}Checking cluster health...${NC}"
for port in 8081 8083 8085; do
  echo "Checking node on port $port..."
  curl -s http://127.0.0.1:$port/health | jq '.' || echo "Failed to connect to port $port"
done

echo -e "${GREEN}Cluster started successfully!${NC}"
echo "Node PIDs: $NODE1_PID, $NODE2_PID, $NODE3_PID"
echo "API endpoints:"
echo "  Node 1: http://127.0.0.1:8081"
echo "  Node 2: http://127.0.0.1:8083"
echo "  Node 3: http://127.0.0.1:8085"
echo ""
echo "To stop the cluster, run: ./scripts/stop-cluster.sh"
echo "To test the cluster, run: ./scripts/test-cluster.sh"
