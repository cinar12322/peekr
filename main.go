package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"peekr/modules"
	"peekr/ui"

	"github.com/charmbracelet/bubbletea"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	refresh, _ := time.ParseDuration(cfg.Refresh)
	if refresh == 0 {
		refresh = 2 * time.Second
	}

	uiCfg := &ui.Config{
		Refresh:   refresh,
		ThemeName: cfg.Theme,
	}
	uiCfg.Widgets.CPU = cfg.Widgets.CPU
	uiCfg.Widgets.Memory = cfg.Widgets.Memory
	uiCfg.Widgets.Disk = cfg.Widgets.Disk
	uiCfg.Widgets.Network = cfg.Widgets.Network
	uiCfg.Widgets.Docker = cfg.Widgets.Docker
	uiCfg.Widgets.Ollama = cfg.Widgets.Ollama
	uiCfg.Widgets.Tasks = cfg.Widgets.Tasks

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "add":
			if len(os.Args) < 3 {
				fmt.Println("Usage: peekr add \"task description\"")
				return
			}
			err := modules.AddTask(os.Args[2])
			if err != nil {
				fmt.Printf("Error adding task: %v\n", err)
			} else {
				fmt.Println("Task added!")
			}
			return
		case "done":
			if len(os.Args) < 3 {
				fmt.Println("Usage: peekr done <id>")
				return
			}
			id, _ := strconv.Atoi(os.Args[2])
			err := modules.DoneTask(id)
			if err != nil {
				fmt.Printf("Error completing task: %v\n", err)
			} else {
				fmt.Println("Task marked as done!")
			}
			return
		case "config":
			fmt.Println("Config file location: config.yaml")
			// In a real app, we could open an editor here
			return
		default:
			fmt.Println("Unknown command")
			return
		}
	}

	p := tea.NewProgram(ui.NewModel(uiCfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
