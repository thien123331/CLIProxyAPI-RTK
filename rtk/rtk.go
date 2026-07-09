package rtk

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed rtk.exe
var rtkBinary []byte

// EnsureBinary extracts rtk.exe to the local bin directory and returns its path.
func EnsureBinary() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	localBin := filepath.Join(homeDir, ".local", "bin")
	rtkPath := filepath.Join(localBin, "rtk.exe")

	if _, err := os.Stat(rtkPath); err == nil {
		return rtkPath, nil
	}

	if err := os.MkdirAll(localBin, 0755); err != nil {
		return "", err
	}

	if err := os.WriteFile(rtkPath, rtkBinary, 0755); err != nil {
		return "", err
	}

	return rtkPath, nil
}

// CompressOutput runs rtk on a shell command and returns compressed output.
func CompressOutput(cmd string, args ...string) (string, error) {
	rtkPath, err := EnsureBinary()
	if err != nil {
		return "", err
	}

	fullArgs := append([]string{cmd}, args...)
	execCmd := exec.Command(rtkPath, fullArgs...)
	output, err := execCmd.CombinedOutput()
	if err != nil {
		return string(output), err
	}

	return string(output), nil
}