package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client represents a Mini Redis client
type Client struct {
	baseURL string
	client  *http.Client
}

// NewClient creates a new Mini Redis client
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SetRequest represents a SET request
type SetRequest struct {
	Value string `json:"value"`
	TTL   *int   `json:"ttl,omitempty"`
}

// APIResponse represents the API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Set sets a key-value pair with optional TTL
func (c *Client) Set(key, value string, ttl *int) error {
	req := SetRequest{
		Value: value,
		TTL:   ttl,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %v", err)
	}

	resp, err := c.client.Post(
		fmt.Sprintf("%s/keys/%s", c.baseURL, key),
		"application/json",
		bytes.NewBuffer(reqBody),
	)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if !apiResp.Success {
		return fmt.Errorf("API error: %s", apiResp.Error)
	}

	return nil
}

// Get retrieves a value by key
func (c *Client) Get(key string) (string, bool, error) {
	resp, err := c.client.Get(fmt.Sprintf("%s/keys/%s", c.baseURL, key))
	if err != nil {
		return "", false, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false, fmt.Errorf("failed to read response: %v", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", false, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if !apiResp.Success {
		return "", false, fmt.Errorf("API error: %s", apiResp.Error)
	}

	// Parse the data field
	data, ok := apiResp.Data.(map[string]interface{})
	if !ok {
		return "", false, fmt.Errorf("invalid response data format")
	}

	value, _ := data["value"].(string)
	exists, _ := data["exists"].(bool)

	return value, exists, nil
}

// Delete removes a key
func (c *Client) Delete(key string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/keys/%s", c.baseURL, key), nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if !apiResp.Success {
		return fmt.Errorf("API error: %s", apiResp.Error)
	}

	return nil
}

// ListKeys returns all keys
func (c *Client) ListKeys() ([]string, error) {
	resp, err := c.client.Get(fmt.Sprintf("%s/keys", c.baseURL))
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if !apiResp.Success {
		return nil, fmt.Errorf("API error: %s", apiResp.Error)
	}

	// Parse the data field
	data, ok := apiResp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response data format")
	}

	keys, _ := data["keys"].([]interface{})
	result := make([]string, len(keys))
	for i, key := range keys {
		result[i], _ = key.(string)
	}

	return result, nil
}

// Health checks the cluster health
func (c *Client) Health() (map[string]interface{}, error) {
	resp, err := c.client.Get(fmt.Sprintf("%s/health", c.baseURL))
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if !apiResp.Success {
		return nil, fmt.Errorf("API error: %s", apiResp.Error)
	}

	data, ok := apiResp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response data format")
	}

	return data, nil
}

// Example usage
func main() {
	// Create a client
	client := NewClient("http://127.0.0.1:8081")

	// Check health
	fmt.Println("Checking cluster health...")
	health, err := client.Health()
	if err != nil {
		fmt.Printf("Health check failed: %v\n", err)
		return
	}
	fmt.Printf("Health: %+v\n\n", health)

	// Set some values
	fmt.Println("Setting values...")
	if err := client.Set("hello", "world", nil); err != nil {
		fmt.Printf("Failed to set 'hello': %v\n", err)
		return
	}

	ttl := 60
	if err := client.Set("temp", "temporary", &ttl); err != nil {
		fmt.Printf("Failed to set 'temp': %v\n", err)
		return
	}

	fmt.Println("Values set successfully!")

	// Get values
	fmt.Println("\nGetting values...")
	value, exists, err := client.Get("hello")
	if err != nil {
		fmt.Printf("Failed to get 'hello': %v\n", err)
		return
	}
	fmt.Printf("hello: %s (exists: %v)\n", value, exists)

	value, exists, err = client.Get("temp")
	if err != nil {
		fmt.Printf("Failed to get 'temp': %v\n", err)
		return
	}
	fmt.Printf("temp: %s (exists: %v)\n", value, exists)

	// List all keys
	fmt.Println("\nListing all keys...")
	keys, err := client.ListKeys()
	if err != nil {
		fmt.Printf("Failed to list keys: %v\n", err)
		return
	}
	fmt.Printf("Keys: %v\n", keys)

	// Delete a key
	fmt.Println("\nDeleting 'temp'...")
	if err := client.Delete("temp"); err != nil {
		fmt.Printf("Failed to delete 'temp': %v\n", err)
		return
	}
	fmt.Println("'temp' deleted successfully!")

	// List keys again
	fmt.Println("\nListing keys after deletion...")
	keys, err = client.ListKeys()
	if err != nil {
		fmt.Printf("Failed to list keys: %v\n", err)
		return
	}
	fmt.Printf("Keys: %v\n", keys)

	fmt.Println("\nExample completed successfully!")
}
