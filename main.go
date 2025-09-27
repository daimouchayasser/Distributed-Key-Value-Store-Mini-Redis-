package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
)

func main() {
	// Command line flags
	var (
		nodeID      = flag.String("node-id", "", "Unique node ID")
		bindAddr    = flag.String("bind", "127.0.0.1:8080", "Bind address for Raft")
		apiAddr     = flag.String("api", "127.0.0.1:8081", "API server address")
		dataDir     = flag.String("data-dir", "./data", "Data directory for Raft")
		bootstrap   = flag.Bool("bootstrap", false, "Bootstrap the cluster")
		peers       = flag.String("peers", "", "Comma-separated list of peer addresses")
		logLevel    = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	)
	flag.Parse()

	// Validate required flags
	if *nodeID == "" {
		fmt.Fprintf(os.Stderr, "Error: --node-id is required\n")
		os.Exit(1)
	}

	// Set up logging
	logger := logrus.New()
	level, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	logger.Infof("Starting Mini Redis node: %s", *nodeID)
	logger.Infof("Raft bind address: %s", *bindAddr)
	logger.Infof("API server address: %s", *apiAddr)
	logger.Infof("Data directory: %s", *dataDir)
	logger.Infof("Bootstrap: %v", *bootstrap)

	// Parse peers
	var peerList []string
	if *peers != "" {
		peerList = parsePeers(*peers)
		logger.Infof("Peers: %v", peerList)
	}

	// Create Raft configuration
	raftConfig := &RaftConfig{
		NodeID:    *nodeID,
		BindAddr:  *bindAddr,
		DataDir:   *dataDir,
		Bootstrap: *bootstrap,
		Peers:     peerList,
		LogLevel:  *logLevel,
	}

	// Create Raft node
	raftNode, err := NewRaftNode(raftConfig)
	if err != nil {
		logger.Fatalf("Failed to create Raft node: %v", err)
	}

	// Start Raft node
	if err := raftNode.Start(); err != nil {
		logger.Fatalf("Failed to start Raft node: %v", err)
	}

	// Create API server
	api := NewAPI(raftNode, *apiAddr)

	// Start API server in a goroutine
	go func() {
		if err := api.Start(); err != nil {
			logger.Fatalf("Failed to start API server: %v", err)
		}
	}()

	// Wait for Raft to become ready
	logger.Info("Waiting for Raft to become ready...")
	for {
		state := raftNode.raft.State()
		if state == raft.Leader || state == raft.Follower {
			logger.Infof("Raft is ready, state: %s", state.String())
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Start cleanup goroutine for expired keys
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				raftNode.fsm.GetStore().CleanupExpired()
			}
		}
	}()

	// Print cluster information
	logger.Infof("Mini Redis is running!")
	logger.Infof("Node ID: %s", *nodeID)
	logger.Infof("Raft State: %s", raftNode.raft.State().String())
	logger.Infof("Leader: %s", raftNode.GetLeader())
	logger.Infof("API Server: http://%s", *apiAddr)
	logger.Infof("Health Check: http://%s/health", *apiAddr)
	logger.Infof("Cluster Info: http://%s/cluster", *apiAddr)

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down...")

	// Stop API server
	if err := api.Stop(); err != nil {
		logger.Errorf("Error stopping API server: %v", err)
	}

	// Stop Raft node
	if err := raftNode.Stop(); err != nil {
		logger.Errorf("Error stopping Raft node: %v", err)
	}

	logger.Info("Shutdown complete")
}

// parsePeers parses comma-separated peer addresses
func parsePeers(peers string) []string {
	var result []string
	for _, peer := range splitString(peers, ",") {
		if peer != "" {
			result = append(result, peer)
		}
	}
	return result
}

// splitString splits a string by delimiter
func splitString(s, delimiter string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i:i+len(delimiter)] == delimiter {
			result = append(result, s[start:i])
			start = i + len(delimiter)
		}
	}
	result = append(result, s[start:])
	return result
}
