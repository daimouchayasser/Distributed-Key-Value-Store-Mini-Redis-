# How Raft Ensures Consistency in Mini Redis

This document explains how the Raft consensus algorithm ensures consistency in our distributed key-value store implementation.

## Overview

Raft is a consensus algorithm designed to be understandable and implementable. It ensures that all nodes in a distributed system agree on the same sequence of operations, providing strong consistency guarantees.

## Key Components

### 1. Leader Election

**Purpose**: Ensure only one node can accept writes at a time.

**How it works**:
- Each node has a unique ID and maintains a term number
- Nodes start as followers and wait for leader heartbeat
- If no heartbeat received, followers become candidates and request votes
- Candidate needs majority votes to become leader
- Only one leader per term (election safety)

**In Mini Redis**:
```go
// Only the leader can accept write operations
func (n *RaftNode) ApplyCommand(cmd *Command) error {
    if !n.IsLeader() {
        return fmt.Errorf("not the leader, current leader: %s", n.GetLeader())
    }
    // ... apply command
}
```

### 2. Log Replication

**Purpose**: Ensure all nodes have the same sequence of operations.

**How it works**:
- All writes go through the leader
- Leader appends entries to its log
- Leader replicates entries to followers
- Entry is committed when majority acknowledges it
- Followers apply committed entries to their state machine

**In Mini Redis**:
```go
// Command is replicated through Raft
func (n *RaftNode) SetValue(key, value string, ttl *time.Duration) error {
    cmd := &Command{
        Type:  SetCommand,
        Key:   key,
        Value: value,
        TTL:   ttlSeconds,
    }
    return n.ApplyCommand(cmd) // This goes through Raft
}
```

### 3. Safety Properties

Raft guarantees several safety properties:

#### Election Safety
- At most one leader can be elected per term
- Prevents split-brain scenarios

#### Leader Append-Only
- Leaders never overwrite or delete log entries
- Ensures log integrity

#### Log Matching
- If two logs contain an entry with same index and term, they are identical
- Guarantees consistency across nodes

#### Leader Completeness
- If a log entry is committed, it will be present in all future leaders
- Ensures durability of committed data

## Consistency Guarantees

### 1. Strong Consistency

**Definition**: All reads return the most recent committed write.

**How Raft ensures it**:
- All writes go through the leader
- Leader only commits entries after majority acknowledgment
- Followers apply entries in the same order
- No stale reads possible

**Example**:
```
Node 1 (Leader): SET key1 = "value1" → Committed
Node 2 (Follower): GET key1 → Returns "value1" (not stale)
Node 3 (Follower): GET key1 → Returns "value1" (not stale)
```

### 2. Linearizability

**Definition**: Operations appear to execute atomically in some total order.

**How Raft ensures it**:
- Single leader serializes all operations
- Log provides total ordering
- Committed entries are applied in order

**Example**:
```
Client A: SET x = 1
Client B: SET x = 2
Client C: GET x

Result: C will always see either 1 or 2, never an inconsistent state
```

### 3. Durability

**Definition**: Committed data survives node failures.

**How Raft ensures it**:
- Entries are committed only after majority acknowledgment
- Majority of nodes have the data before commit
- Can survive minority failures

**Example**:
```
3-node cluster: Node1 (Leader), Node2, Node3
SET key = "value" → Committed (majority has it)
Node1 fails → Node2 or Node3 becomes leader
Data is still available and consistent
```

## Fault Tolerance

### Failure Scenarios

#### 1. Single Node Failure (Minority)
- **Scenario**: 1 out of 3 nodes fails
- **Result**: System continues operating
- **Why**: Majority (2 nodes) still available
- **Recovery**: Failed node can rejoin and catch up

#### 2. Multiple Node Failures (Majority)
- **Scenario**: 2 out of 3 nodes fail
- **Result**: System becomes unavailable
- **Why**: No majority available for consensus
- **Recovery**: Restart nodes to restore majority

#### 3. Network Partition
- **Scenario**: Network splits cluster into two groups
- **Result**: Only majority group continues operating
- **Why**: Minority group cannot achieve consensus
- **Recovery**: Network heals, minority group catches up

### Split-Brain Prevention

Raft prevents split-brain scenarios through:

1. **Single Leader**: Only one leader per term
2. **Majority Requirement**: Leader needs majority to commit
3. **Term-based Elections**: Higher term always wins

## Implementation Details

### 1. Command Structure

```go
type Command struct {
    Type  CommandType `json:"type"`
    Key   string      `json:"key"`
    Value string      `json:"value,omitempty"`
    TTL   *int64      `json:"ttl,omitempty"`
}
```

### 2. FSM Implementation

```go
func (f *RaftFSM) Apply(log *raft.Log) interface{} {
    var cmd Command
    json.Unmarshal(log.Data, &cmd)
    
    switch cmd.Type {
    case SetCommand:
        // Apply SET operation
    case DeleteCommand:
        // Apply DELETE operation
    }
}
```

### 3. Snapshot Support

```go
func (f *RaftFSM) Snapshot() (raft.FSMSnapshot, error) {
    return &RaftSnapshot{store: f.store}, nil
}
```

## Performance Characteristics

### Write Performance
- **Latency**: O(log replication time)
- **Throughput**: Limited by network bandwidth
- **Consistency**: Strong consistency guaranteed

### Read Performance
- **Local Reads**: Can read from any node (eventual consistency)
- **Consistent Reads**: Must read from leader (strong consistency)
- **Our Implementation**: Reads from local store (eventual consistency)

### Network Requirements
- **Minimum Nodes**: 3 for fault tolerance
- **Majority**: (N+1)/2 nodes must be available
- **Network**: Reliable network required for consistency

## Trade-offs

### Advantages
- **Strong Consistency**: Guaranteed data consistency
- **Fault Tolerance**: Survives minority failures
- **Understandable**: Clear, implementable algorithm
- **Safety**: No data loss under normal operation

### Disadvantages
- **Write Latency**: Must wait for majority acknowledgment
- **Availability**: Cannot operate without majority
- **Complexity**: More complex than eventual consistency
- **Network Dependency**: Requires reliable network

## Best Practices

### 1. Cluster Sizing
- **Minimum**: 3 nodes (survives 1 failure)
- **Recommended**: 5 nodes (survives 2 failures)
- **Maximum**: 7 nodes (diminishing returns)

### 2. Network Configuration
- **Low Latency**: Place nodes in same data center
- **High Availability**: Distribute across availability zones
- **Monitoring**: Monitor network health and latency

### 3. Operational Considerations
- **Backup**: Regular snapshots for disaster recovery
- **Monitoring**: Track leader elections and log replication
- **Scaling**: Add nodes gradually to avoid instability

## Conclusion

Raft provides strong consistency guarantees through:

1. **Single Leader**: Serializes all operations
2. **Log Replication**: Ensures all nodes have same data
3. **Majority Consensus**: Prevents split-brain scenarios
4. **Safety Properties**: Guarantees data integrity

This makes it ideal for systems requiring strong consistency, such as our distributed key-value store, where data integrity is more important than availability.

The trade-off is increased complexity and potential for reduced availability during network partitions, but the consistency guarantees make it suitable for critical applications where data correctness is paramount.
