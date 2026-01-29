package main

import (
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/fsnotify/fsnotify"
)

//go:embed binaries/rclone.exe
var rclone []byte

//go:embed binaries/rclonemacos
var rclonemacos []byte

//go:embed binaries/rclonelinux
var rclonelinux []byte

func main() {

	log.Println("starting searchpaper sync tool")

	choosenBinary := rclone
	tmpDir := os.TempDir()
	rclonePath := filepath.Join(tmpDir, "rclone-embedded.exe")

	if runtime.GOOS == "windows" {
		choosenBinary = rclone
		rclonePath = filepath.Join(tmpDir, "rclone-embedded.exe")
	}

	if runtime.GOOS == "darwin" {
		choosenBinary = rclonemacos
		rclonePath = filepath.Join(tmpDir, "rclone-embedded")
	}

	if runtime.GOOS == "linux" {
		choosenBinary = rclonelinux
		rclonePath = filepath.Join(tmpDir, "rclone-embedded")
	}

	observedFolder := "observed-folder"
	bucket := fmt.Sprintf("minio:%s", observedFolder)

	os.Setenv("RCLONE_CONFIG", ".conf")

	/* os.Setenv("RCLONE_CONFIG_S3_TYPE", "s3")
	os.Setenv("RCLONE_CONFIG_S3_PROVIDER", "Minio")
	os.Setenv("RCLONE_CONFIG_S3_ACCESS_KEY_ID", "minio")
	os.Setenv("RCLONE_CONFIG_S3_SECRET_ACCESS_KEY", "miniosecret")
	os.Setenv("RCLONE_CONFIG_S3_ENDPOINT", "http://localhost:9000") */

	log.Println("setting up observable folder")
	err := os.Mkdir(observedFolder, os.ModePerm)

	if errors.Is(err, os.ErrNotExist) != false {
		log.Fatalln(err.Error())
	}

	err = os.WriteFile(rclonePath, choosenBinary, 0755)
	if err != nil {
		log.Fatal(err)
	}

	CreateBucket(rclonePath, bucket)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	log.Println("start listening for changes")
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Write) {
					log.Println("modified file:", event.Name, "syncing...")
					Sync(rclonePath, observedFolder, bucket)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	// Add a path.
	err = watcher.Add(observedFolder)
	if err != nil {
		log.Fatal(err)
	}

	// Block main goroutine forever.
	<-make(chan struct{})

}
