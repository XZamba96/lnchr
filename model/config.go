package model

import (
	"encoding/json"
	"sort"
)

type Config struct {
	Projects []*Project `json:"projects"`
}

func (c *Config) SortByLastAccessed() {
	sort.Slice(c.Projects, func(i, j int) bool {
		return c.Projects[i].LastAccessed > c.Projects[j].LastAccessed
	})
}

func (c *Config) FromJson(jsonBytes []byte) Config {
	var config Config
	err := json.Unmarshal(jsonBytes, &config)
	if err != nil {
		panic(err)
	}
	return config
}

func (c *Config) ToJson() []byte {
	jsonBytes, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		panic(err)
	}
	return jsonBytes
}
