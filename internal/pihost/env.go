package pihost

import (
	"os"
)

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
