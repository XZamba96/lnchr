package utils

import (
	"os"
	"path/filepath"
	"zamba/lnchr/model"
)

var dir, _ = os.UserConfigDir()
var path = filepath.Join(dir, "lnchr", "config.json")

func LoadConfig() *model.Config {
	data, _ := os.ReadFile(path)
	var config model.Config
	config = config.FromJson(data)
	config.SortByLastAccessed()
	return &config
}

func SaveConfig(config *model.Config) {
	data := config.ToJson()
	os.WriteFile(path, data, os.ModePerm)
}
