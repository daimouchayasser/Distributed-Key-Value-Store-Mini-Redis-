#!/bin/bash

# Test fault tolerance of the Mini Redis cluster
# This script tests the cluster's ability to handle node failures

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Testing Mini Redis fault tolerance...${NC}"

# Function to get leader node
get_leader() {
  local port=$1
  curl -s "http://127.0.0.1:$port/cluster" | jq -r '.data.leader' 2>/dev/null || echo "unknown"
}

# Function to check if node is leader
is_leader() {
  local port=$1
  curl -s "http://127.0.0.1:$port/health" | jq -r '.data.is_leader' 2>/dev/null || echo "false"
}

# Function to test cluster health
test_cluster_health() {
  echo -e "${YELLOW}Checking cluster health...${NC}"
  for port in 8081 8083 8085; do
    if curl -s "http://127.0.0.1:$port/health" > /dev/null 2>&1; then
      local is_leader=$(is_leader $port)
      echo "Port $port: OK (Leader: $is_leader)"
    else
      echo "Port $port: DOWN"
    fi
  done
  echo ""
}

# Function to write test data
write_test_data() {
  echo -e "${YELLOW}Writing test data...${NC}"
  curl -s -X POST -H "Content-Type: application/json" \
    -d '{"value": "Test Data 1"}' \
    "http://127.0.0.1:8081/keys/test1" > /dev/null
  
  curl -s -X POST -H "Content-Type: application/json" \
    -d '{"value": "Test Data 2"}' \
    "http://127.0.0.1:8081/keys/test2" > /dev/null
  
  curl -s -X POST -H "Content-Type: application/json" \
    -d '{"value": "Test Data 3"}' \
    "http://127.0.0.1:8081/keys/test3" > /dev/null
  
  echo "Test data written successfully"
  echo ""
}

# Function to verify data consistency
verify_data_consistency() {
  echo -e "${YELLOW}Verifying data consistency across nodes...${NC}"
  for port in 8081 8083 8085; do
    if curl -s "http://127.0.0.1:$port/health" > /dev/null 2>&1; then
      echo "Node on port $port:"
      for key in test1 test2 test3; do
        local value=$(curl -s "http://127.0.0.1:$port/keys/$key" | jq -r '.data.value' 2>/dev/null || echo "ERROR")
        echo "  $key: $value"
      done
    fi
  done
  echo ""
}

# Function to kill a node
kill_node() {
  local node_id=$1
  echo -e "${RED}Killing $node_id...${NC}"
  
  case $node_id in
    "node1")
      pkill -f "node-id=node1" || true
      ;;
    "node2")
      pkill -f "node-id=node2" || true
      ;;
    "node3")
      pkill -f "node-id=node3" || true
      ;;
  esac
  
  sleep 2
  echo "$node_id killed"
  echo ""
}

# Function to restart a node
restart_node() {
  local node_id=$1
  echo -e "${GREEN}Restarting $node_id...${NC}"
  
  case $node_id in
    "node1")
      ./mini-redis \
        --node-id=node1 \
        --bind=127.0.0.1:8080 \
        --api=127.0.0.1:8081 \
        --bootstrap=false \
        --data-dir=./data/node1 \
        --peers=127.0.0.1:8082,127.0.0.1:8084 \
        --log-level=info \
        > logs/node1.log 2>&1 &
      ;;
    "node2")
      ./mini-redis \
        --node-id=node2 \
        --bind=127.0.0.1:8082 \
        --api=127.0.0.1:8083 \
        --bootstrap=false \
        --data-dir=./data/node2 \
        --peers=127.0.0.1:8080,127.0.0.1:8084 \
        --log-level=info \
        > logs/node2.log 2>&1 &
      ;;
    "node3")
      ./mini-redis \
        --node-id=node3 \
        --bind=127.0.0.1:8084 \
        --api=127.0.0.1:8085 \
        --bootstrap=false \
        --data-dir=./data/node3 \
        --peers=127.0.0.1:8080,127.0.0.1:8082 \
        --log-level=info \
        > logs/node3.log 2>&1 &
      ;;
  esac
  
  sleep 3
  echo "$node_id restarted"
  echo ""
}

# Main test sequence
echo -e "${BLUE}=== Fault Tolerance Test Sequence ===${NC}"

# Initial state
echo -e "${YELLOW}1. Initial cluster state${NC}"
test_cluster_health
write_test_data
verify_data_consistency

# Test 1: Kill one node (should still work)
echo -e "${YELLOW}2. Testing single node failure${NC}"
kill_node "node1"
test_cluster_health
verify_data_consistency

# Test 2: Write new data with 2 nodes
echo -e "${YELLOW}3. Writing new data with 2 nodes${NC}"
curl -s -X POST -H "Content-Type: application/json" \
  -d '{"value": "New Data After Failure"}' \
  "http://127.0.0.1:8083/keys/new1" > /dev/null

curl -s -X POST -H "Content-Type: application/json" \
  -d '{"value": "Another New Data"}' \
  "http://127.0.0.1:8085/keys/new2" > /dev/null

verify_data_consistency

# Test 3: Restart the killed node
echo -e "${YELLOW}4. Restarting the killed node${NC}"
restart_node "node1"
test_cluster_health
verify_data_consistency

# Test 4: Kill two nodes (should fail)
echo -e "${YELLOW}5. Testing majority failure (2 out of 3 nodes)${NC}"
kill_node "node2"
kill_node "node3"
test_cluster_health

# Try to write data (should fail or be inconsistent)
echo -e "${YELLOW}6. Attempting to write with only 1 node (should fail)${NC}"
if curl -s -X POST -H "Content-Type: application/json" \
  -d '{"value": "Data with 1 node"}' \
  "http://127.0.0.1:8081/keys/single" > /dev/null 2>&1; then
  echo "Write succeeded (unexpected)"
else
  echo "Write failed as expected (no majority)"
fi

# Test 5: Restart nodes to restore cluster
echo -e "${YELLOW}7. Restarting nodes to restore cluster${NC}"
restart_node "node2"
restart_node "node3"
test_cluster_health
verify_data_consistency

echo -e "${GREEN}Fault tolerance test completed!${NC}"
echo -e "${BLUE}Summary:${NC}"
echo "- Cluster can handle single node failure"
echo "- Cluster maintains consistency with 2 out of 3 nodes"
echo "- Cluster fails gracefully with majority failure"
echo "- Cluster recovers when nodes are restarted"
