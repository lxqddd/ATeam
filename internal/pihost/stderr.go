package pihost

import (
	"net/url"
	"sort"
	"strings"
	"sync"
)

const maxStderrBytes = 8 << 10

const redactedMarker = "[redacted]"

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
