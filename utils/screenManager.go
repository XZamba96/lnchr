package utils

import (
	"fmt"
	"time"
	"zamba/lnchr/model"

	"os/exec"

	"github.com/eiannone/keyboard"
)

const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
)

func HanldeCharInput(state *model.State, char rune, key keyboard.Key) {
	switch state.Page {
	case model.PageProjects:
		handleProjectsInput(state, char, key)
	case model.PageAddProject:
		handleAddProjectInput(state, char, key)
	case model.PageSearch:
		handleSearchInput(state, char, key)
	}
}

func handleProjectsInput(state *model.State, char rune, key keyboard.Key) {
	// Handle input for Projects page
	switch char {
	case 'a':
		state.Page = model.PageAddProject
	case 's':
		state.Page = model.PageSearch
	}
	switch key {
	case keyboard.KeyArrowUp:
		if state.ProjectIndex > 0 {
			state.ProjectIndex--
		}
	case keyboard.KeyArrowDown:
		if state.ProjectIndex < len(state.Config.Projects)-1 {
			state.ProjectIndex++
		}
	case keyboard.KeyEnter:
		// Logic to open the selected project can be added here
		project := state.Config.Projects[state.ProjectIndex]
		println(Green + "Opening project: " + project.Ide + Reset)
		project.LastAccessed = time.Now().Unix()
		SaveConfig(&state.Config)
		var command string = project.Ide + " " + project.Path
		println(Cyan + "Executing command: " + command + Reset)
		// Here you would normally execute the command to open the IDE
		cmd := exec.Command(project.Ide, project.Path)
		cmd.Start()
		state.MustExit = true
	}

}

func handleAddProjectInput(state *model.State, char rune, key keyboard.Key) {
	// Handle input for Add Project page
}

func handleSearchInput(state *model.State, char rune, key keyboard.Key) {
	// Handle input for Search page
}

func RenderScreen(state model.State) {
	switch state.Page {
	case model.PageProjects:
		renderProjectsScreen(state)
	case model.PageAddProject:
		renderAddProjectScreen(state)
	case model.PageSearch:
		renderSearchScreen(state)
	}
	fmt.Println("\nPress Esc to quit.")
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}
func renderProjectsScreen(state model.State) {
	clearScreen()
	fmt.Println(Cyan + "=== Projects ===" + Reset)
	for i, project := range state.Config.Projects {
		if i == state.ProjectIndex {
			fmt.Println(Green + ">" + project.Name + " - " + project.Path + Reset)
		} else {
			fmt.Println(" " + project.Name + " - " + project.Path)
		}
	}
}

func renderAddProjectScreen(state model.State) {
	clearScreen()
	fmt.Println(Yellow + "=== Add Project ===" + Reset)
	fmt.Println("Feature not implemented yet.")
}

func renderSearchScreen(state model.State) {
	clearScreen()
	fmt.Println(Magenta + "=== Search Projects ===" + Reset)
	fmt.Println("Feature not implemented yet.")
}
