package pihost

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const maxLineBytes = 16 << 20

const maxStderrBytes = 8 << 10

const redactedMarker = "[redacted]"

// closeGrace is how long Close waits for pi to exit after its stdin closes
// before terminating the process tree.
var closeGrace = 2 * time.Second

type Client struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	events    chan wireEvent
	responses map[string]chan Response
	mu        sync.Mutex
	writeMu   sync.Mutex
	done      chan struct{}
	closing   chan struct{}
	closeOnce sync.Once
	stderr    *stderrTail
	secrets   []string
	err       error

	// killEscalated records that Close terminated the process tree itself
	// after closeGrace, and preKillErr is the error observed before it did.
	killEscalated bool
	preKillErr    error
}

func Start(ctx context.Context, spec Spec) (*Client, error) {
	cmd := exec.CommandContext(ctx, spec.Bin, spec.Args...)
	cmd.Dir = spec.Dir
	env := childEnvMap(spec.Env)
	cmd.Env = envSlice(env)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr := &stderrTail{secrets: sensitiveEnvValues(env)}
	cmd.Stderr = stderr
	configureCommand(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	client := &Client{
		cmd:       cmd,
		stdin:     stdin,
		events:    make(chan wireEvent, 256),
		responses: map[string]chan Response{},
		done:      make(chan struct{}),
		closing:   make(chan struct{}),
		stderr:    stderr,
		secrets:   stderr.secrets,
	}
	go client.run(stdout)
	return client, nil
}

func (c *Client) Events() <-chan wireEvent {
	return c.events
}

func (c *Client) Done() <-chan struct{} {
	return c.done
}

func (c *Client) WaitSettled(ctx context.Context) error {
	for {
		select {
		case raw, ok := <-c.events:
			if !ok {
				return errors.New("pi process exited")
			}
			var envelope struct {
				Type string `json:"type"`
			}
			if err := json.Unmarshal(raw, &envelope); err != nil {
				continue
			}
			if envelope.Type == "agent_settled" {
				return nil
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (c *Client) ExitError() error {
	c.mu.Lock()
	err := c.err
	c.mu.Unlock()
	tail := redactSecrets(c.stderr.String(), c.secrets)
	switch {
	case err != nil && tail != "":
		return fmt.Errorf("%w; stderr: %s", err, tail)
	case err != nil:
		return err
	case tail != "":
		return fmt.Errorf("pi stderr: %s", tail)
	default:
		return nil
	}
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

// Close shuts the client down: it closes stdin, waits closeGrace for pi to
// exit, and terminates the process tree if it doesn't. A kill Close performs
// itself is expected, so the resulting SIGKILL is not reported as an error; an
// error the process produced before the kill still is. Callers that need the
// exit reason use ExitError.
func (c *Client) Close() error {
	// Closing first releases a dispatcher that is blocked handing events to a
	// consumer which has stopped reading; otherwise the read loop never reaches
	// EOF and done never closes.
	c.closeOnce.Do(func() { close(c.closing) })
	_ = c.stdin.Close()
	select {
	case <-c.done:
	case <-time.After(closeGrace):
		c.mu.Lock()
		c.killEscalated = true
		c.preKillErr = c.err
		c.mu.Unlock()
		killProcessTree(c.cmd)
		select {
		case <-c.done:
		case <-time.After(closeGrace):
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.killEscalated {
		return c.preKillErr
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
		if err := c.ExitError(); err != nil {
			return Response{}, err
		}
		return Response{}, errors.New("pi process exited")
	}
}

func (c *Client) run(stdout io.Reader) {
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
	select {
	case c.events <- wireEvent(append([]byte(nil), line...)):
	case <-c.closing:
	}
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

type stderrTail struct {
	mu      sync.Mutex
	data    []byte
	secrets []string
}

func (s *stderrTail) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = append(s.data, p...)
	// Redact before trimming: truncation must never split a secret, or the
	// surviving fragment would no longer match and leak in ExitError.
	s.data = []byte(redactSecrets(string(s.data), s.secrets))
	if over := len(s.data) - maxStderrBytes; over > 0 {
		s.data = append([]byte(nil), s.data[over:]...)
	}
	return len(p), nil
}

func (s *stderrTail) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(string(s.data))
}

func sensitiveEnvValues(env map[string]string) []string {
	var secrets []string
	for key, value := range env {
		if value == "" {
			continue
		}
		upper := strings.ToUpper(key)
		if strings.Contains(upper, "KEY") || strings.Contains(upper, "TOKEN") ||
			strings.Contains(upper, "SECRET") || strings.Contains(upper, "PASSWORD") {
			secrets = append(secrets, value)
		}
		secrets = append(secrets, urlCredentials(value)...)
	}
	sort.Slice(secrets, func(i, j int) bool { return len(secrets[i]) > len(secrets[j]) })
	return secrets
}

// urlCredentials extracts the userinfo and password from URL-shaped values
// such as proxy settings (http://user:pass@host), whose credentials would
// otherwise survive redaction.
func urlCredentials(value string) []string {
	if !strings.Contains(value, "://") {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.User == nil {
		return nil
	}
	var credentials []string
	if userinfo := parsed.User.String(); userinfo != "" {
		credentials = append(credentials, userinfo)
	}
	if password, ok := parsed.User.Password(); ok && password != "" {
		credentials = append(credentials, password)
	}
	return credentials
}

func redactSecrets(text string, secrets []string) string {
	for _, secret := range secrets {
		text = strings.ReplaceAll(text, secret, redactedMarker)
	}
	return text
}

// baseEnvKeys are the parent variables a pi process needs to run; everything
// else stays out so unrelated host env never reaches pi.
var baseEnvKeys = []string{
	"PATH", "HOME", "TMPDIR", "TEMP", "TMP", "LANG", "LC_ALL", "LC_CTYPE",
	"TZ", "TERM", "USER", "LOGNAME", "SHELL",
	"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "ALL_PROXY",
	"http_proxy", "https_proxy", "no_proxy", "all_proxy",
	"SSL_CERT_FILE", "SSL_CERT_DIR", "NODE_EXTRA_CA_CERTS",
	"SystemRoot", "COMSPEC", "PATHEXT", "USERPROFILE", "HOMEDRIVE", "HOMEPATH",
	"APPDATA", "LOCALAPPDATA",
}

// childEnvMap builds the environment a pi process receives: the base variables
// it needs from the host, overridden by the explicit Spec values. The parent
// environment is never inherited wholesale.
func childEnvMap(extra map[string]string) map[string]string {
	env := make(map[string]string, len(baseEnvKeys)+len(extra))
	for _, key := range baseEnvKeys {
		if value, ok := os.LookupEnv(key); ok {
			env[key] = value
		}
	}
	for key, value := range extra {
		env[key] = value
	}
	return env
}

func envSlice(env map[string]string) []string {
	out := make([]string, 0, len(env))
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}
