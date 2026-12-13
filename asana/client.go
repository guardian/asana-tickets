package asana

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type AsanaResponse struct {
	StatusCode int
	Body       string
}

func (r *AsanaResponse) GetError() error {
	if r.StatusCode >= 200 && r.StatusCode <= 299 {
		return nil
	} else {
		return fmt.Errorf("Server returned %d: %s", r.StatusCode, r.Body)
	}
}

type AsanaClient struct {
	httpClient *http.Client
	accessKey  string
}

func NewAsanaClient(httpClient *http.Client, accessKey string) *AsanaClient {
	return &AsanaClient{
		httpClient: httpClient,
		accessKey:  accessKey,
	}
}

func (c *AsanaClient) sendRequest(method string, urlPath string, body any) (*AsanaResponse, error) {
	var err error
	var reader io.Reader

	if body != nil {
		contentBytes, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(contentBytes)
	}

	url := fmt.Sprintf("https://app.asana.com/api/1.0/%s", urlPath)
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", c.accessKey))

	response, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer response.Body.Close()
	bodyContent, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	result := AsanaResponse{
		StatusCode: response.StatusCode,
		Body:       string(bodyContent),
	}
	return &result, nil
}

func (c *AsanaClient) GetTask(taskGID string) (*AsanaTask, error) {
	urlPath := fmt.Sprintf("tasks/%s", taskGID)
	response, err := c.sendRequest("GET", urlPath, nil)
	if err != nil {
		return nil, err
	}

	maybeServerError := response.GetError()
	if maybeServerError != nil {
		return nil, maybeServerError
	}
	var task AsanaTaskBody
	err = json.Unmarshal([]byte(response.Body), &task)
	if err != nil {
		log.Printf("invalid incoming data was %s", response.Body)
		return nil, err
	}
	return &task.Data, nil
}

func (c *AsanaClient) GetProjectSections(projectGID string) (*[]AsanaEntity, error) {
	urlPath := fmt.Sprintf("projects/%s/sections", projectGID)
	response, err := c.sendRequest("GET", urlPath, nil)
	if err != nil {
		return nil, err
	}
	maybeServerError := response.GetError()
	if maybeServerError != nil {
		return nil, maybeServerError
	}
	var sections AsanaEntityListBody
	err = json.Unmarshal([]byte(response.Body), &sections)
	if err != nil {
		log.Printf("invalid incoming data was %s", response.Body)
		return nil, err
	}
	return &sections.Data, nil
}

func (c *AsanaClient) CreateTask(req *AsanaTaskRequest) (*AsanaTask, error) {
	urlPath := "tasks"
	wrappedRequest := CreateTaskRequest{
		Data: *req,
	}
	response, err := c.sendRequest("POST", urlPath, &wrappedRequest)
	if err != nil {
		return nil, err
	}
	maybeServerError := response.GetError()
	if maybeServerError != nil {
		contentJson, _ := json.Marshal(&wrappedRequest)
		log.Printf("sent content was %s", string(contentJson))
		return nil, maybeServerError
	}
	var newTask AsanaTaskBody
	err = json.Unmarshal([]byte(response.Body), &newTask)
	if err != nil {
		log.Printf("invalid incoming data was %s", response.Body)
		return nil, err
	}
	return &newTask.Data, nil
}
