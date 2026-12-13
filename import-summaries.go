package main

import (
	"encoding/json"
	"io"
	"os"
)

type SummarisedContent struct {
	TaskName string
	TaskBody string
}

func LoadSummarisedContentJSON(filename string) (*[]SummarisedContent, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	var data []SummarisedContent
	err = json.Unmarshal(content, &data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}
