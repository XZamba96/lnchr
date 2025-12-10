package main

import (
	"fmt"
	"os"
	"path/filepath"
	"zamba/lnchr/model"
	"zamba/lnchr/utils"

	"github.com/eiannone/keyboard"
)

var dir, _ = os.UserConfigDir()
var path = filepath.Join(dir, "lnchr", "config.json")

func main() {
	// Load configuration
	ensureConfig()
	config := utils.LoadConfig()
	state := model.NewState(*config, model.PageProjects)
	keyboard.Open()
	defer keyboard.Close()
	utils.RenderScreen(state)
	for {
		char, key, _ := keyboard.GetKey()
		utils.HanldeCharInput(&state, char, key)
		utils.RenderScreen(state)
		if char == 'q' || key == keyboard.KeyEsc || key == keyboard.KeyCtrlC {
			break
		}
		if state.MustExit {
			break
		}
	}
}

func ensureConfig() {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Printf("Config not found on %s, creating...\n", path)
		os.MkdirAll(filepath.Dir(path), os.ModePerm)
		defaultConfig := `{	"projects": []}`
		os.WriteFile(path, []byte(defaultConfig), os.ModePerm)
	}
}
