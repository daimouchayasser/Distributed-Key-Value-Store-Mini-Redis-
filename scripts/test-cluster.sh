#!/bin/bash

# Test the Mini Redis cluster
# This script performs various tests to verify cluster functionality

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Testing Mini Redis cluster...${NC}"

# Test function
test_api() {
  local port=$1
  local test_name=$2
  local url=$3
  local method=${4:-GET}
  local data=$5
  
  echo -e "${YELLOW}Testing $test_name on port $port...${NC}"
  
  if [ "$method" = "POST" ] || [ "$method" = "PUT" ]; then
    response=$(curl -s -X $method -H "Content-Type: application/json" -d "$data" "$url")
  else
    response=$(curl -s -X $method "$url")
  fi
  
  echo "$response" | jq '.' || echo "Response: $response"
  echo ""
}

# Wait for cluster to be ready
echo -e "${YELLOW}Waiting for cluster to be ready...${NC}"
sleep 3

# Test health endpoints
echo -e "${BLUE}=== Health Check Tests ===${NC}"
test_api 8081 "Node 1 Health" "http://127.0.0.1:8081/health"
test_api 8083 "Node 2 Health" "http://127.0.0.1:8083/health"
test_api 8085 "Node 3 Health" "http://127.0.0.1:8085/health"

# Test cluster information
echo -e "${BLUE}=== Cluster Information Tests ===${NC}"
test_api 8081 "Node 1 Cluster Info" "http://127.0.0.1:8081/cluster"
test_api 8083 "Node 2 Cluster Info" "http://127.0.0.1:8083/cluster"
test_api 8085 "Node 3 Cluster Info" "http://127.0.0.1:8085/cluster"

# Test key-value operations
echo -e "${BLUE}=== Key-Value Operations Tests ===${NC}"

# Set some values
test_api 8081 "Set key1" "http://127.0.0.1:8081/keys/key1" "POST" '{"value": "Hello World", "ttl": 60}'
test_api 8081 "Set key2" "http://127.0.0.1:8081/keys/key2" "POST" '{"value": "Distributed Systems", "ttl": 120}'
test_api 8081 "Set key3" "http://127.0.0.1:8081/keys/key3" "POST" '{"value": "Raft Consensus"}'

# Get values from different nodes
echo -e "${YELLOW}Testing read consistency across nodes...${NC}"
test_api 8081 "Get key1 from Node 1" "http://127.0.0.1:8081/keys/key1"
test_api 8083 "Get key1 from Node 2" "http://127.0.0.1:8083/keys/key1"
test_api 8085 "Get key1 from Node 3" "http://127.0.0.1:8085/keys/key1"

test_api 8081 "Get key2 from Node 1" "http://127.0.0.1:8081/keys/key2"
test_api 8083 "Get key2 from Node 2" "http://127.0.0.1:8083/keys/key2"
test_api 8085 "Get key2 from Node 3" "http://127.0.0.1:8085/keys/key2"

# List all keys
echo -e "${YELLOW}Testing key listing...${NC}"
test_api 8081 "List keys from Node 1" "http://127.0.0.1:8081/keys"
test_api 8083 "List keys from Node 2" "http://127.0.0.1:8083/keys"
test_api 8085 "List keys from Node 3" "http://127.0.0.1:8085/keys"

# Test delete operation
echo -e "${YELLOW}Testing delete operation...${NC}"
test_api 8081 "Delete key2" "http://127.0.0.1:8081/keys/key2" "DELETE"

# Verify deletion across nodes
test_api 8081 "Get deleted key2 from Node 1" "http://127.0.0.1:8081/keys/key2"
test_api 8083 "Get deleted key2 from Node 2" "http://127.0.0.1:8083/keys/key2"
test_api 8085 "Get deleted key2 from Node 3" "http://127.0.0.1:8085/keys/key2"

# Test TTL
echo -e "${YELLOW}Testing TTL functionality...${NC}"
test_api 8081 "Set key with TTL" "http://127.0.0.1:8081/keys/ttl-key" "POST" '{"value": "This will expire", "ttl": 5}'
test_api 8081 "Get key with TTL" "http://127.0.0.1:8081/keys/ttl-key"

echo -e "${YELLOW}Waiting 6 seconds for TTL to expire...${NC}"
sleep 6

test_api 8081 "Get expired key" "http://127.0.0.1:8081/keys/ttl-key"

echo -e "${GREEN}All tests completed!${NC}"
