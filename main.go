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
	action := flag.String("a", "", "Action to perform - get-task, list-sections, test-add, load-data")
	taskId := flag.String("task", "", "Task ID to load")
	projectId := flag.String("project", "", "Project ID to list")
	input := flag.String("input", "", "json file of tasks to input")
	dryrun := flag.Bool("dry-run", false, "if set, don't make actual changes")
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
	case "test-add":
		cfg, err := LoadConfig("config.yaml")
		if err != nil {
			log.Fatalf("Could not load config: %s", err)
		}
		customFields := cfg.AssembleCustomFields()
		projectIds := cfg.AssembleProjectIds()
		newTask, err := asana.NewTask("Test task", "## Test task\n\nThis is a test to see if a card will arrive", true, customFields, projectIds)
		if err != nil {
			log.Fatalf("Could not prepare test task: %s", err)
		}
		if !*dryrun {
			response, err := asclient.CreateTask(newTask)
			if err != nil {
				log.Fatalf("Asana client error: %s", err)
			}
			var url string
			if response.Url != nil {
				url = *response.Url
			} else {
				url = "(no url provided)"
			}
			log.Printf("Card created with ID %s: %s", response.GID, url)
		}
	case "load-data":
		data, err := LoadSummarisedContentJSON(*input)
		if err != nil {
			log.Fatalf("Could not load data summaries: %s", err)
		}

		cfg, err := LoadConfig("config.yaml")
		if err != nil {
			log.Fatalf("Could not load config: %s", err)
		}
		customFields := cfg.AssembleCustomFields()
		projectIds := cfg.AssembleProjectIds()

		tasks := make([]*asana.AsanaTaskRequest, len(*data))

		for i, summ := range *data {
			tasks[i], err = asana.NewTask(summ.TaskName, summ.TaskBody, true, customFields, projectIds)
			if err != nil {
				log.Fatalf("Could not convert summary %d into a task: %s", i, err)
			}
		}

		if *dryrun {
			spew.Dump(tasks)
		} else {
			for _, newTask := range tasks {
				response, err := asclient.CreateTask(newTask)
				if err != nil {
					log.Fatalf("Asana client error: %s", err)
				}
				var url string
				if response.Url != nil {
					url = *response.Url
				} else {
					url = "(no url provided)"
				}
				log.Printf("'%s': Card created with ID %s: %s", newTask.Name, response.GID, url)
			}
		}
	default:
		log.Fatal("You must use get-project or list-sections as the action")
	}

}
