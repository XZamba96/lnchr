package model

import (
	"encoding/json"
	"fmt"
	"time"
)

type Project struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Path         string `json:"path"`
	Ide          string `json:"ide"`
	LastAccessed int64  `json:"lastAccessed"`
}

func PrintDate(project Project) {
	var timestamp = time.Unix(0, project.LastAccessed*int64(time.Millisecond))
	fmt.Printf("Last Accessed: %s\n", timestamp.String())
}

func (project *Project) FromJson(jsonString string) Project {
	err := json.Unmarshal([]byte(jsonString), project)
	if err != nil {
		fmt.Print("Error unmarshalling project json: ")
		panic(err)
	}
	return *project
}
