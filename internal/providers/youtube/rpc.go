package youtube

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// RPCError represents a structured error returned by the Kotlin streaming adapter.
type RPCError struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Category  string `json:"category"`
	Retryable bool   `json:"retryable"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("streaming adapter error [%s/%d]: %s", e.Category, e.Code, e.Message)
}

type rpcRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      string         `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// HealthStatus describes the adapter readiness response.
type HealthStatus struct {
	Status       string   `json:"status"`
	Adapter      string   `json:"adapter"`
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"`
}

// AdapterClient manages JSON-RPC communication over stdio with the Kotlin adapter.
type AdapterClient struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	writeMu sync.Mutex

	pendingMu sync.Mutex
	pending   map[string]chan rpcResponse

	nextID atomic.Uint64
	done   chan struct{}
	closed atomic.Bool
}

// NewProcessClient launches the Kotlin streaming adapter JAR and connects over stdio.
func NewProcessClient(javaBin, jarPath string) (*AdapterClient, error) {
	if javaBin == "" {
		javaBin = "java"
	}
	cmd := exec.Command(javaBin, "-jar", jarPath)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start streaming adapter: %w", err)
	}

	c := NewClientWithStreams(stdin, stdout)
	c.cmd = cmd
	return c, nil
}

// NewClientWithStreams creates an AdapterClient from existing stdio streams (useful for testing).
func NewClientWithStreams(stdin io.WriteCloser, stdout io.Reader) *AdapterClient {
	c := &AdapterClient{
		stdin:   stdin,
		pending: make(map[string]chan rpcResponse),
		done:    make(chan struct{}),
	}
	go c.readLoop(stdout)
	return c
}

func (c *AdapterClient) readLoop(stdout io.Reader) {
	defer close(c.done)
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var resp rpcResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			continue
		}
		c.pendingMu.Lock()
		ch, ok := c.pending[resp.ID]
		if ok {
			delete(c.pending, resp.ID)
		}
		c.pendingMu.Unlock()
		if ok {
			ch <- resp
		}
	}

	if scanErr := scanner.Err(); scanErr != nil {
		fmt.Fprintf(os.Stderr, "[overtune] streaming adapter readLoop error: %v\n", scanErr)
	}

	// Wake any remaining callers if the stream closes unexpectedly.
	c.pendingMu.Lock()
	for id, ch := range c.pending {
		delete(c.pending, id)
		ch <- rpcResponse{
			ID: id,
			Error: &RPCError{
				Code:      -32099,
				Message:   "streaming adapter stream closed",
				Category:  "adapter_closed",
				Retryable: true,
			},
		}
	}
	c.pendingMu.Unlock()
}

// Call invokes a JSON-RPC method and decodes the result into out.
func (c *AdapterClient) Call(ctx context.Context, method string, params map[string]any, out any) error {
	if c.closed.Load() {
		return errors.New("streaming adapter is closed")
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
	}

	id := fmt.Sprintf("req-%d", c.nextID.Add(1))
	ch := make(chan rpcResponse, 1)

	c.pendingMu.Lock()
	c.pending[id] = ch
	c.pendingMu.Unlock()

	if err := c.sendRequest(rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}); err != nil {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return err
	}

	select {
	case <-c.done:
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return &RPCError{
			Code:      -32099,
			Message:   "streaming adapter stream closed",
			Category:  "adapter_closed",
			Retryable: true,
		}
	case <-ctx.Done():
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		// Best-effort cancellation notification to the adapter.
		_ = c.sendRequest(rpcRequest{
			JSONRPC: "2.0",
			ID:      fmt.Sprintf("cancel-%d", c.nextID.Add(1)),
			Method:  "cancel",
			Params:  map[string]any{"id": id},
		})
		return ctx.Err()
	case resp := <-ch:
		if resp.Error != nil {
			return resp.Error
		}
		if out != nil && len(resp.Result) > 0 {
			if err := json.Unmarshal(resp.Result, out); err != nil {
				return fmt.Errorf("decode %s result: %w", method, err)
			}
		}
		return nil
	}
}

// Health checks adapter readiness.
func (c *AdapterClient) Health(ctx context.Context) (HealthStatus, error) {
	var status HealthStatus
	err := c.Call(ctx, "health", nil, &status)
	return status, err
}

// Close shuts down the adapter stdin and waits up to 2s before killing a hung process.
func (c *AdapterClient) Close() error {
	if c.closed.Swap(true) {
		return nil
	}
	err := c.stdin.Close()

	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
		if c.cmd != nil && c.cmd.Process != nil {
			_ = c.cmd.Process.Kill()
		}
		<-c.done
	}

	if c.cmd != nil && c.cmd.Process != nil {
		waitDone := make(chan struct{})
		go func() {
			_ = c.cmd.Wait()
			close(waitDone)
		}()
		select {
		case <-waitDone:
		case <-time.After(2 * time.Second):
			_ = c.cmd.Process.Kill()
		}
	}
	return err
}

func (c *AdapterClient) sendRequest(req rpcRequest) error {
	payload, err := json.Marshal(req)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_, err = c.stdin.Write(append(payload, '\n'))
	return err
}
