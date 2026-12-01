package piruntime

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func ResolvePiBinary() (string, error) {
	if value := strings.TrimSpace(os.Getenv("ATEAM_PI_BIN")); value != "" {
		return value, nil
	}
	if bin, err := exec.LookPath("pi"); err == nil {
		return bin, nil
	}
	executable, err := os.Executable()
	if err == nil {
		executable, _ = filepath.EvalSymlinks(executable)
		base := filepath.Dir(executable)
		for _, candidate := range []string{
			filepath.Join(base, "pi-runtime", "pi", "pi"),
			filepath.Join(base, "..", "Resources", "pi-runtime", "pi", "pi"),
		} {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}
	return "", fmt.Errorf(
		"pi runtime not found; reinstall ATeam or set ATEAM_PI_BIN",
	)
}

func PiVersion() (string, error) {
	bin, err := ResolvePiBinary()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, bin, "--version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}
