package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Go picks the system calls for time by kernel version. On devices with Android 8-10 and kernel 5.1 or
// newer it picks calls that Android doesn't allow to apps, and Android kills the server at start:
// https://github.com/golang/go/issues/83366. The older calls work everywhere, up to the year 2038.
const (
	timeCallsChoice = `	if kv, ok := getKernelVersion(); ok {
		use64bitsTimeOn32bits = kv.GE(5, 1)
		return
	}
	use64bitsTimeOn32bits = probeFutexTime64()
`
	alwaysOlderTimeCalls = `	use64bitsTimeOn32bits = false
`
)

// Writes a file for the -overlay flag of go build, with the fixes that 32-bit linux and android builds
// need in Go's own source, and prints its path.
func main() {
	log.SetFlags(0)
	overlay, err := writeOverlay(filepath.Join(os.TempDir(), "torrserver-go-overlay"))
	if err != nil {
		log.Fatalln("go overlay:", err)
	}
	fmt.Println(overlay)
}

func writeOverlay(dir string) (string, error) {
	goroot, err := serverGoroot()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	replacements := map[string]string{}
	original := filepath.Join(goroot, "src", "runtime", "os_linux32.go")
	source, err := os.ReadFile(original)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// Go before 1.26 only has the older calls.
	case err != nil:
		return "", err
	case bytes.Count(source, []byte(timeCallsChoice)) != 1:
		return "", fmt.Errorf("%s is not as expected, check if golang/go#83366 is fixed in this Go version and update gen_go_overlay.go", original)
	default:
		fixed := filepath.Join(dir, "os_linux32.go")
		source = bytes.Replace(source, []byte(timeCallsChoice), []byte(alwaysOlderTimeCalls), 1)
		if err := os.WriteFile(fixed, source, 0o644); err != nil {
			return "", err
		}
		replacements[original] = fixed
	}

	content, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		return "", err
	}
	overlay := filepath.Join(dir, "overlay.json")
	return overlay, os.WriteFile(overlay, content, 0o644)
}

// serverGoroot asks in the server directory, because its go.mod can select another Go version than the
// installed one.
func serverGoroot() (string, error) {
	cmd := exec.Command("go", "env", "GOROOT")
	cmd.Dir = "server"
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go env GOROOT: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}
