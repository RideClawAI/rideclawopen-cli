package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
	debug   bool
}

type Response struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"request_id"`
}

func New(baseURL, token string, debug bool) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
		debug: debug,
	}
}

func (c *Client) Call(ctx context.Context, method, path string, body any) (*Response, error) {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+"/"+strings.TrimLeft(path, "/"), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.debug {
		fmt.Printf("[DEBUG] %s %s\n", method, path)
		fmt.Printf("[DEBUG] Authorization: Bearer %s\n", maskToken(c.token))
		if len(bodyBytes) > 0 {
			fmt.Printf("[DEBUG] Body: %s\n", string(bodyBytes))
		}
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if c.debug {
		fmt.Printf("[DEBUG] Status: %d\n", resp.StatusCode)
		fmt.Printf("[DEBUG] Response: %s\n", string(respBody))
	}

	var result Response
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("unmarshal response: %w", err)
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if result.Message != "" {
			return &result, fmt.Errorf("HTTP error (status=%d): %s", resp.StatusCode, result.Message)
		}
		return &result, fmt.Errorf("HTTP error (status=%d)", resp.StatusCode)
	}
	if result.Code != 0 {
		return &result, fmt.Errorf("API error (code=%d): %s", result.Code, result.Message)
	}

	return &result, nil
}

func maskToken(token string) string {
	if len(token) < 20 {
		return "****"
	}
	return token[:12] + "..." + token[len(token)-4:]
}
