package main

import (
	"flag"
	"fmt"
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
	action := flag.String("a", "", "Action to perform - get-task, list-sections")
	taskId := flag.String("task", "", "Task ID to load")
	projectId := flag.String("project", "", "Project ID to list")
	flag.Parse()

	accessKey, err := loadAccessKey()
	if err != nil {
		log.Fatalf("Could not load file access-token: %s", err)
	}

	httpClient := &http.Client{}
	asclient := asana.NewAsanaClient(httpClient, accessKey)

	switch *action {
	case "get-task":
		if *taskId == "" {
			log.Fatal("you must specify a task GUID in --task")
		}

		task, err := asclient.GetTask(*taskId)
		if err != nil {
			log.Fatalf("Asana client error: %s", err)
		}
		spew.Dump(task)
	case "list-sections":
		if *projectId == "" {
			log.Fatal("you must specify a project GUID in --project")
		}

		sections, err := asclient.GetProjectSections(*projectId)
		if err != nil {
			log.Fatalf("Asana client error: %s", err)
		}

		for _, s := range *sections {
			fmt.Printf("- %s %s\n", s.GID, s.Name)
		}
		log.Printf("Got %d sections for project %s", len(*sections), *projectId)
	default:
		log.Fatal("You must use get-project or list-sections as the action")
	}

}
