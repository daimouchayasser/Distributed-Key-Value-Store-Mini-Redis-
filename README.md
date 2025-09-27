# Mini Redis - Distributed Key-Value Store

A distributed key-value store implemented in Go using the Raft consensus algorithm. This project demonstrates how to build a fault-tolerant, consistent distributed system.

## Features

- **In-memory key-value store** with SET, GET, and TTL operations
- **Raft consensus protocol** for distributed consistency
- **Fault tolerance** - continues operating with minority node failures
- **HTTP API** for client interactions
- **Automatic leader election** and failover
- **Snapshot and log replication** for data durability

## Architecture

### Components

1. **Store** (`store.go`): Basic in-memory key-value store with TTL support
2. **RaftFSM** (`fsm.go`): Raft Finite State Machine for state replication
3. **RaftNode** (`raft_node.go`): Raft node management and cluster operations
4. **API** (`api.go`): HTTP API server for client interactions
5. **Main** (`main.go`): Application entry point and CLI

### Raft Consensus

The system uses HashiCorp's Raft implementation to ensure:

- **Leader Election**: One node acts as leader, others as followers
- **Log Replication**: All writes go through the leader and are replicated
- **Safety**: Strong consistency guarantees
- **Fault Tolerance**: Can survive minority node failures (e.g., 1 out of 3, 2 out of 5)

## Quick Start

### Prerequisites

- Go 1.21 or later
- Git

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd Distributed-Key-Value-Store-Mini-Redis-
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o mini-redis
```

### Running a Cluster

#### Start the first node (bootstrap):
```bash
./mini-redis --node-id=node1 --bind=127.0.0.1:8080 --api=127.0.0.1:8081 --bootstrap=true --data-dir=./data/node1
```

#### Start additional nodes:
```bash
# Node 2
./mini-redis --node-id=node2 --bind=127.0.0.1:8082 --api=127.0.0.1:8083 --data-dir=./data/node2 --peers=127.0.0.1:8080

# Node 3
./mini-redis --node-id=node3 --bind=127.0.0.1:8084 --api=127.0.0.1:8085 --data-dir=./data/node3 --peers=127.0.0.1:8080,127.0.0.1:8082
```

### Using the API

#### Health Check
```bash
curl http://127.0.0.1:8081/health
```

#### Cluster Information
```bash
curl http://127.0.0.1:8081/cluster
```

#### Set a value
```bash
curl -X POST http://127.0.0.1:8081/keys/mykey \
  -H "Content-Type: application/json" \
  -d '{"value": "Hello World", "ttl": 60}'
```

#### Get a value
```bash
curl http://127.0.0.1:8081/keys/mykey
```

#### Delete a value
```bash
curl -X DELETE http://127.0.0.1:8081/keys/mykey
```

#### List all keys
```bash
curl http://127.0.0.1:8081/keys
```

## How Raft Ensures Consistency

### 1. Leader Election
- Only one node can be the leader at a time
- Leaders are elected by majority vote
- If a leader fails, a new leader is elected automatically

### 2. Log Replication
- All write operations go through the leader
- Leader replicates log entries to followers
- Entry is committed only when majority of nodes acknowledge it

### 3. Safety Properties
- **Election Safety**: At most one leader can be elected per term
- **Leader Append-Only**: Leaders never overwrite or delete entries
- **Log Matching**: If two logs contain an entry with same index and term, they are identical
- **Leader Completeness**: If a log entry is committed, it will be present in all future leaders

### 4. Fault Tolerance
- System can survive up to (N-1)/2 node failures
- For 3 nodes: can survive 1 failure
- For 5 nodes: can survive 2 failures
- For 7 nodes: can survive 3 failures

### 5. Consistency Guarantees
- **Strong Consistency**: All reads return the most recent committed write
- **Linearizability**: Operations appear to execute atomically in some total order
- **Durability**: Committed data survives node failures

## Configuration Options

| Flag | Description | Default |
|------|-------------|---------|
| `--node-id` | Unique node identifier | Required |
| `--bind` | Raft bind address | 127.0.0.1:8080 |
| `--api` | API server address | 127.0.0.1:8081 |
| `--data-dir` | Data directory | ./data |
| `--bootstrap` | Bootstrap the cluster | false |
| `--peers` | Comma-separated peer addresses | "" |
| `--log-level` | Log level (debug, info, warn, error) | info |

## Example Scripts

See the `scripts/` directory for example scripts to:
- Start a 3-node cluster
- Test fault tolerance
- Perform load testing
- Monitor cluster health

## Testing Fault Tolerance

1. Start a 3-node cluster
2. Write some data through the leader
3. Kill the leader node
4. Observe automatic failover to a new leader
5. Verify data consistency across remaining nodes

## Limitations

- In-memory storage (data lost on restart)
- No persistence to disk (except Raft logs)
- No authentication or authorization
- No data compression or encryption
- Single-threaded API server

## Future Enhancements

- Persistent storage backend
- Authentication and authorization
- Data compression and encryption
- Metrics and monitoring
- Horizontal scaling
- Data sharding
- Backup and restore

## License

MIT License
