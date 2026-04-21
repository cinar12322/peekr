package modules

import (
	"os/exec"
	"strings"
)

type Container struct {
	Name   string
	Status string // "up" or "down"
	Uptime string
	Ports  string
}

func GetDockerStats() []Container {
	cmd := exec.Command("docker", "ps", "-a", "--format", "{{.Names}}|{{.Status}}|{{.Ports}}")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var containers []Container
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 3 {
			continue
		}

		status := "down"
		uptime := "down"
		if strings.HasPrefix(parts[1], "Up") {
			status = "up"
			uptime = strings.TrimPrefix(parts[1], "Up ")
			// Simplify uptime string
			uptime = strings.Split(uptime, " (")[0]
		}

		containers = append(containers, Container{
			Name:   parts[0],
			Status: status,
			Uptime: uptime,
			Ports:  parts[2],
		})
	}

	return containers
}
