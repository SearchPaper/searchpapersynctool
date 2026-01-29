package main

import (
	_ "embed"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

//go:embed binaries/rclone.exe
var rclone []byte

//go:embed binaries/rclonemacos
var rclonemacos []byte

//go:embed binaries/rclonelinux
var rclonelinux []byte

func main() {
	log.Println("starting searchpaper sync tool")
	os.Setenv("RCLONE_CONFIG", ".conf")

	if err := writeAndExecRclone(); err != nil {
		log.Fatal(err)
	}
}

func writeAndExecRclone() error {
	tmpDir, err := os.MkdirTemp("", "rclone-*")
	if err != nil {
		return err
	}

	var (
		rclonePath string
		data       []byte
		mountPoint string
	)

	switch runtime.GOOS {
	case "windows":
		rclonePath = filepath.Join(tmpDir, "rclone.exe")
		data = rclone
		mountPoint = "X:"

	case "darwin":
		if _, err := os.Stat("/dev/fuse"); err != nil {
			return errors.New("macFUSE not installed or not enabled")
		}
		rclonePath = filepath.Join(tmpDir, "rclone")
		data = rclonemacos
		mountPoint = "/Volumes/virtual"

	case "linux":
		if _, err := os.Stat("/dev/fuse"); err != nil {
			return errors.New("FUSE not available")
		}
		rclonePath = filepath.Join(tmpDir, "rclone")
		data = rclonelinux
		mountPoint = "/mnt/virtual"

	default:
		return errors.New("unsupported OS")
	}

	if err := os.WriteFile(rclonePath, data, 0755); err != nil {
		return err
	}

	cmd := exec.Command(
		rclonePath,
		"mount",
		"minio:virtual",
		mountPoint,
		"--vfs-cache-mode", "full",
		"--log-level", "INFO",
		"--links",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
