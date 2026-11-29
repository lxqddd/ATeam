package pihost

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
	"time"

	"github.com/google/uuid"
)

const maxLineBytes = 16 << 20

type Client struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	events    chan wireEvent
	responses map[string]chan Response
	mu        sync.Mutex
	writeMu   sync.Mutex
	done      chan struct{}
	err       error
}

func Start(ctx context.Context, spec Spec) (*Client, error) {
	cmd := exec.CommandContext(ctx, spec.Bin, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = append(os.Environ(), envSlice(spec.Env)...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	client := &Client{
		cmd:       cmd,
		stdin:     stdin,
		events:    make(chan wireEvent, 256),
		responses: map[string]chan Response{},
		done:      make(chan struct{}),
	}
	go client.run(stdout, stderr)
	return client, nil
}

func (c *Client) Events() <-chan wireEvent {
	return c.events
}

func (c *Client) Prompt(ctx context.Context, text string) error {
	_, err := c.request(ctx, Command{Type: "prompt", Message: text})
	return err
}

func (c *Client) Abort(ctx context.Context) error {
	_, err := c.request(ctx, Command{Type: "abort"})
	return err
}

func (c *Client) Call(ctx context.Context, command Command) (json.RawMessage, error) {
	response, err := c.request(ctx, command)
	if err != nil {
		return nil, err
	}
	return response.Data, nil
}

func (c *Client) Close() error {
	_ = c.stdin.Close()
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
		_ = c.cmd.Process.Kill()
		<-c.done
	}
	return c.err
}

func (c *Client) request(ctx context.Context, command Command) (Response, error) {
	command.ID = uuid.NewString()
	response := make(chan Response, 1)
	c.mu.Lock()
	c.responses[command.ID] = response
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.responses, command.ID)
		c.mu.Unlock()
	}()

	payload, err := json.Marshal(command)
	if err != nil {
		return Response{}, err
	}
	c.writeMu.Lock()
	_, err = c.stdin.Write(append(payload, '\n'))
	c.writeMu.Unlock()
	if err != nil {
		return Response{}, err
	}

	select {
	case resp := <-response:
		if !resp.Success {
			return Response{}, fmt.Errorf("%s rejected: %s", command.Type, resp.Error)
		}
		return resp, nil
	case <-ctx.Done():
		return Response{}, ctx.Err()
	case <-c.done:
		if c.err != nil {
			return Response{}, c.err
		}
		return Response{}, errors.New("pi process exited")
	}
}

func (c *Client) run(stdout, stderr io.Reader) {
	go c.drainStderr(stderr)
	c.readLoop(stdout)
	c.setErr(c.cmd.Wait())
	close(c.events)
	close(c.done)
}

func (c *Client) readLoop(stdout io.Reader) {
	reader := bufio.NewReaderSize(stdout, 64*1024)
	for {
		line, err := readLine(reader)
		if len(line) > 0 {
			c.dispatch(line)
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				c.setErr(err)
			}
			return
		}
	}
}

func (c *Client) dispatch(line []byte) {
	var env envelope
	if err := json.Unmarshal(line, &env); err != nil {
		return
	}
	if env.Type == "response" {
		var resp Response
		if err := json.Unmarshal(line, &resp); err != nil {
			return
		}
		c.mu.Lock()
		ch := c.responses[resp.ID]
		c.mu.Unlock()
		if ch != nil {
			select {
			case ch <- resp:
			default:
			}
		}
		return
	}
	c.events <- wireEvent(append([]byte(nil), line...))
}

func (c *Client) drainStderr(stderr io.Reader) {
	_, _ = io.Copy(io.Discard, stderr)
}

func (c *Client) setErr(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err == nil {
		c.err = err
	}
}

func readLine(reader *bufio.Reader) ([]byte, error) {
	var buffer []byte
	for {
		chunk, err := reader.ReadSlice('\n')
		buffer = append(buffer, chunk...)
		if len(buffer) > maxLineBytes {
			return nil, fmt.Errorf("line exceeds %d bytes", maxLineBytes)
		}
		if err == nil {
			break
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return buffer, err
	}
	for len(buffer) > 0 && (buffer[len(buffer)-1] == '\n' || buffer[len(buffer)-1] == '\r') {
		buffer = buffer[:len(buffer)-1]
	}
	return buffer, nil
}

func envSlice(env map[string]string) []string {
	out := make([]string, 0, len(env))
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}
