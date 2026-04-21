package modules

import (
	"os/exec"
	"strings"
)

type OllamaModel struct {
	Name   string
	Status string // "loaded" or "idle"
}

func GetOllamaStats() []OllamaModel {
	// Get all models
	cmdList := exec.Command("ollama", "list")
	outList, err := cmdList.Output()
	if err != nil {
		return nil
	}

	// Get running models
	cmdPs := exec.Command("ollama", "ps")
	outPs, _ := cmdPs.Output()
	runningModels := string(outPs)

	lines := strings.Split(strings.TrimSpace(string(outList)), "\n")
	var models []OllamaModel
	for i, line := range lines {
		if i == 0 || line == "" { // Skip header
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		name := fields[0]
		status := "idle"
		if strings.Contains(runningModels, name) {
			status = "loaded"
		}

		models = append(models, OllamaModel{
			Name:   name,
			Status: status,
		})
	}

	return models
}
