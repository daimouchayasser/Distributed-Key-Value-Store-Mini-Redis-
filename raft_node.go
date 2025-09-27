package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/raft"
	"github.com/hashicorp/raft-boltdb"
	"github.com/sirupsen/logrus"
)

// RaftNode represents a Raft node in the cluster
type RaftNode struct {
	raft   *raft.Raft
	fsm    *RaftFSM
	config *RaftConfig
	logger *logrus.Logger
}

// RaftConfig holds configuration for the Raft node
type RaftConfig struct {
	NodeID      string
	BindAddr    string
	DataDir     string
	Bootstrap   bool
	Peers       []string
	LogLevel    string
}

// NewRaftNode creates a new Raft node
func NewRaftNode(config *RaftConfig) (*RaftNode, error) {
	logger := logrus.New()
	level, err := logrus.ParseLevel(config.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	fsm := NewRaftFSM()

	// Create Raft configuration
	raftConfig := raft.DefaultConfig()
	raftConfig.LocalID = raft.ServerID(config.NodeID)
	raftConfig.Logger = logger

	// Create the data directory
	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %v", err)
	}

	// Create the log store
	logStore, err := raftboltdb.NewBoltStore(filepath.Join(config.DataDir, "raft.db"))
	if err != nil {
		return nil, fmt.Errorf("failed to create log store: %v", err)
	}

	// Create the stable store
	stableStore, err := raftboltdb.NewBoltStore(filepath.Join(config.DataDir, "stable.db"))
	if err != nil {
		return nil, fmt.Errorf("failed to create stable store: %v", err)
	}

	// Create the snapshot store
	snapshotStore, err := raft.NewFileSnapshotStore(config.DataDir, 3, os.Stdout)
	if err != nil {
		return nil, fmt.Errorf("failed to create snapshot store: %v", err)
	}

	// Create the transport
	addr, err := net.ResolveTCPAddr("tcp", config.BindAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve bind address: %v", err)
	}

	transport, err := raft.NewTCPTransport(config.BindAddr, addr, 3, 10*time.Second, os.Stdout)
	if err != nil {
		return nil, fmt.Errorf("failed to create transport: %v", err)
	}

	// Create the Raft instance
	raftInstance, err := raft.NewRaft(raftConfig, fsm, logStore, stableStore, snapshotStore, transport)
	if err != nil {
		return nil, fmt.Errorf("failed to create raft: %v", err)
	}

	node := &RaftNode{
		raft:   raftInstance,
		fsm:    fsm,
		config: config,
		logger: logger,
	}

	// Bootstrap the cluster if this is the first node
	if config.Bootstrap {
		configuration := raft.Configuration{
			Servers: []raft.Server{
				{
					ID:      raft.ServerID(config.NodeID),
					Address: raft.ServerAddress(config.BindAddr),
				},
			},
		}
		raftInstance.BootstrapCluster(configuration)
	}

	return node, nil
}

// Start starts the Raft node
func (n *RaftNode) Start() error {
	n.logger.Infof("Starting Raft node %s on %s", n.config.NodeID, n.config.BindAddr)
	return nil
}

// Stop stops the Raft node
func (n *RaftNode) Stop() error {
	n.logger.Info("Stopping Raft node")
	future := n.raft.Shutdown()
	return future.Error()
}

// IsLeader returns true if this node is the leader
func (n *RaftNode) IsLeader() bool {
	return n.raft.State() == raft.Leader
}

// GetLeader returns the current leader's address
func (n *RaftNode) GetLeader() string {
	return string(n.raft.Leader())
}

// ApplyCommand applies a command to the cluster
func (n *RaftNode) ApplyCommand(cmd *Command) error {
	if !n.IsLeader() {
		return fmt.Errorf("not the leader, current leader: %s", n.GetLeader())
	}

	cmdBytes, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("failed to marshal command: %v", err)
	}

	future := n.raft.Apply(cmdBytes, 10*time.Second)
	return future.Error()
}

// GetValue retrieves a value from the store (read-only operation)
func (n *RaftNode) GetValue(key string) (string, bool) {
	return n.fsm.GetStore().Get(key)
}

// SetValue sets a value in the store
func (n *RaftNode) SetValue(key, value string, ttl *time.Duration) error {
	var ttlSeconds *int64
	if ttl != nil {
		seconds := int64(ttl.Seconds())
		ttlSeconds = &seconds
	}

	cmd := &Command{
		Type:  SetCommand,
		Key:   key,
		Value: value,
		TTL:   ttlSeconds,
	}

	return n.ApplyCommand(cmd)
}

// DeleteValue deletes a value from the store
func (n *RaftNode) DeleteValue(key string) error {
	cmd := &Command{
		Type: DeleteCommand,
		Key:  key,
	}

	return n.ApplyCommand(cmd)
}

// GetClusterState returns the current cluster state
func (n *RaftNode) GetClusterState() map[string]interface{} {
	state := make(map[string]interface{})
	state["node_id"] = n.config.NodeID
	state["state"] = n.raft.State().String()
	state["leader"] = n.GetLeader()
	state["is_leader"] = n.IsLeader()
	
	// Get cluster configuration
	config := n.raft.GetConfiguration()
	if config.Error() == nil {
		servers := make([]map[string]string, 0)
		for _, server := range config.Configuration().Servers {
			servers = append(servers, map[string]string{
				"id":      string(server.ID),
				"address": string(server.Address),
			})
		}
		state["servers"] = servers
	}

	return state
}

// AddPeer adds a new peer to the cluster
func (n *RaftNode) AddPeer(peerID, peerAddr string) error {
	if !n.IsLeader() {
		return fmt.Errorf("not the leader, current leader: %s", n.GetLeader())
	}

	future := n.raft.AddVoter(raft.ServerID(peerID), raft.ServerAddress(peerAddr), 0, 0)
	return future.Error()
}

// RemovePeer removes a peer from the cluster
func (n *RaftNode) RemovePeer(peerID string) error {
	if !n.IsLeader() {
		return fmt.Errorf("not the leader, current leader: %s", n.GetLeader())
	}

	future := n.raft.RemoveServer(raft.ServerID(peerID), 0, 0)
	return future.Error()
}
