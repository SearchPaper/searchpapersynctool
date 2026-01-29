package main

import (
	"os"
	"os/exec"
)

func CreateBucket(rclonePath string, bucket string) {
	cmd := exec.Command(
		rclonePath,
		"mkdir",
		bucket,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
}
