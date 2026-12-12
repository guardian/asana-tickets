package main

import (
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/davecgh/go-spew/spew"
	"github.com/guardian/asana-tickets/asana"
)

func loadAccessKey() (string, error) {
	f, err := os.Open("access-token")
	if err != nil {
		return "", err
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(content)), err
}

func main() {
	taskId := flag.String("task", "", "Task ID to load for testing")
	flag.Parse()

	accessKey, err := loadAccessKey()
	if err != nil {
		log.Fatalf("Could not load file access-token: %s", err)
	}

	httpClient := &http.Client{}
	asclient := asana.NewAsanaClient(httpClient, accessKey)

	if *taskId == "" {
		log.Fatal("you must specify a task GUID in --task")
	}

	task, err := asclient.GetTask(*taskId)
	if err != nil {
		log.Fatalf("Asana client error: %s", err)
	}
	spew.Dump(task)
}
