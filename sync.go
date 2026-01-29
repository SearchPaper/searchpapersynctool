package main

import (
	"log"
	"os"
	"os/exec"
)

func Sync(rclonePath string, observedFolder string, bucket string) {
	cmd := exec.Command(
		rclonePath,
		"--size-only",
		"sync",
		observedFolder,
		bucket,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
