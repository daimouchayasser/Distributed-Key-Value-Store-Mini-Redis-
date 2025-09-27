package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/hashicorp/raft"
)

// CommandType represents the type of operation
type CommandType string

const (
	SetCommand    CommandType = "SET"
	DeleteCommand CommandType = "DELETE"
)

// Command represents a command to be applied to the FSM
type Command struct {
	Type  CommandType `json:"type"`
	Key   string      `json:"key"`
	Value string      `json:"value,omitempty"`
	TTL   *int64      `json:"ttl,omitempty"` // TTL in seconds
}

// RaftFSM implements the raft.FSM interface
type RaftFSM struct {
	store *Store
}

// NewRaftFSM creates a new Raft FSM
func NewRaftFSM() *RaftFSM {
	return &RaftFSM{
		store: NewStore(),
	}
}

// Apply applies a log entry to the FSM
func (f *RaftFSM) Apply(log *raft.Log) interface{} {
	var cmd Command
	if err := json.Unmarshal(log.Data, &cmd); err != nil {
		return fmt.Errorf("failed to unmarshal command: %v", err)
	}

	switch cmd.Type {
	case SetCommand:
		var ttl *time.Duration
		if cmd.TTL != nil {
			duration := time.Duration(*cmd.TTL) * time.Second
			ttl = &duration
		}
		f.store.Set(cmd.Key, cmd.Value, ttl)
		return nil

	case DeleteCommand:
		f.store.Delete(cmd.Key)
		return nil

	default:
		return fmt.Errorf("unknown command type: %s", cmd.Type)
	}
}

// Snapshot returns a snapshot of the current state
func (f *RaftFSM) Snapshot() (raft.FSMSnapshot, error) {
	return &RaftSnapshot{store: f.store}, nil
}

// Restore restores the FSM from a snapshot
func (f *RaftFSM) Restore(rc io.ReadCloser) error {
	defer rc.Close()

	// Create a new store for restoration
	f.store = NewStore()

	// Read and apply all commands from the snapshot
	decoder := json.NewDecoder(rc)
	for {
		var cmd Command
		if err := decoder.Decode(&cmd); err == io.EOF {
			break
		} else if err != nil {
			return fmt.Errorf("failed to decode command: %v", err)
		}

		// Apply the command
		switch cmd.Type {
		case SetCommand:
			var ttl *time.Duration
			if cmd.TTL != nil {
				duration := time.Duration(*cmd.TTL) * time.Second
				ttl = &duration
			}
			f.store.Set(cmd.Key, cmd.Value, ttl)
		case DeleteCommand:
			f.store.Delete(cmd.Key)
		}
	}

	return nil
}

// GetStore returns the underlying store (for read operations)
func (f *RaftFSM) GetStore() *Store {
	return f.store
}

// RaftSnapshot implements the raft.FSMSnapshot interface
type RaftSnapshot struct {
	store *Store
}

// Persist saves the snapshot to the given sink
func (s *RaftSnapshot) Persist(sink raft.SnapshotSink) error {
	// Get all keys and their values
	keys := s.store.GetAllKeys()
	
	// Write each key-value pair as a command
	encoder := json.NewEncoder(sink)
	for _, key := range keys {
		value, exists := s.store.Get(key)
		if !exists {
			continue // Skip expired keys
		}

		cmd := Command{
			Type:  SetCommand,
			Key:   key,
			Value: value,
		}
		
		if err := encoder.Encode(cmd); err != nil {
			sink.Cancel()
			return fmt.Errorf("failed to encode command: %v", err)
		}
	}

	sink.Close()
	return nil
}

// Release is called when the snapshot is no longer needed
func (s *RaftSnapshot) Release() {}
