package ui

import (
	"fmt"
	"strings"

	"peekr/modules"

	"github.com/charmbracelet/lipgloss"
)

func ProgressBar(width int, percent float64, theme Theme) string {
	filled := int(float64(width) * (percent / 100.0))
	if filled > width {
		filled = width
	}
	empty := width - filled

	bar := lipgloss.NewStyle().Foreground(theme.Success).Render(strings.Repeat("█", filled))
	rest := lipgloss.NewStyle().Foreground(theme.Subtext).Render(strings.Repeat("░", empty))

	return bar + rest
}

func RenderCPU(stats modules.CPUStats, theme Theme) string {
	title := theme.TitleStyle().Render("CPU & RAM")
	
	cpuRow := fmt.Sprintf("CPU  %3.0f%% %s", stats.Percent, ProgressBar(10, stats.Percent, theme))
	tempRow := fmt.Sprintf("Temp %3.0f°C", stats.Temp)
	gpuRow := fmt.Sprintf("GPU  %3.0f%% %s", stats.GPU, ProgressBar(10, stats.GPU, theme))

	content := lipgloss.JoinVertical(lipgloss.Left, title, cpuRow, gpuRow, tempRow)
	return theme.BoxStyle().Render(content)
}

func RenderMemory(stats modules.MemoryStats, theme Theme) string {
	ramGB := float64(stats.Used) / (1024 * 1024 * 1024)
	totalGB := float64(stats.Total) / (1024 * 1024 * 1024)
	
	ramRow := fmt.Sprintf("RAM  %.1f/%.0fGB %s", ramGB, totalGB, ProgressBar(10, stats.UsedPercent, theme))
	
	swapUsedGB := float64(stats.SwapUsed) / (1024 * 1024 * 1024)
	swapTotalGB := float64(stats.SwapTotal) / (1024 * 1024 * 1024)
	swapRow := fmt.Sprintf("Swap %.1f/%.1fGB", swapUsedGB, swapTotalGB)

	return lipgloss.JoinVertical(lipgloss.Left, ramRow, swapRow)
}

func RenderDocker(containers []modules.Container, theme Theme) string {
	title := theme.TitleStyle().Render("DOCKER")
	var lines []string
	
	if len(containers) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(theme.Subtext).Render("No containers"))
	}

	for _, c := range containers {
		icon := lipgloss.NewStyle().Foreground(theme.Success).Render("●")
		if c.Status == "down" {
			icon = lipgloss.NewStyle().Foreground(theme.Critical).Render("○")
		}
		
		name := lipgloss.NewStyle().Width(12).Render(c.Name)
		uptime := lipgloss.NewStyle().Foreground(theme.Subtext).Render(c.Uptime)
		
		lines = append(lines, fmt.Sprintf("%s %s %s", icon, name, uptime))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, title, lipgloss.JoinVertical(lipgloss.Left, lines...))
	return theme.BoxStyle().Render(content)
}

func RenderTasks(tasks []modules.Task, cursor int, theme Theme) string {
	title := theme.TitleStyle().Render("TASKS")
	var lines []string

	if len(tasks) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(theme.Subtext).Render("No tasks"))
	}

	for i, t := range tasks {
		cursorStr := "  "
		if i == cursor {
			cursorStr = lipgloss.NewStyle().Foreground(theme.Title).Render("> ")
		}

		icon := lipgloss.NewStyle().Foreground(theme.Subtext).Render("○")
		desc := t.Description
		if t.Done {
			icon = lipgloss.NewStyle().Foreground(theme.Success).Render("✓")
			desc = lipgloss.NewStyle().Strikethrough(true).Foreground(theme.Subtext).Render(desc)
		}
		
		line := fmt.Sprintf("%s%s %s", cursorStr, icon, desc)
		if i == cursor {
			line = lipgloss.NewStyle().Bold(true).Render(line)
		}
		lines = append(lines, line)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, title, lipgloss.JoinVertical(lipgloss.Left, lines...))
	return theme.BoxStyle().Render(content)
}

func RenderNetwork(stats modules.NetworkStats, theme Theme) string {
	title := theme.TitleStyle().Render("NETWORK")
	
	ifaceRow := fmt.Sprintf("%s %s", stats.Interface, stats.IP)
	pingRow := fmt.Sprintf("Ping %s", stats.Ping)
	speedRow := fmt.Sprintf("↓ %.1fMB/s ↑ %.1fMB/s", float64(stats.Download)/(1024*1024), float64(stats.Upload)/(1024*1024))

	content := lipgloss.JoinVertical(lipgloss.Left, title, ifaceRow, pingRow, speedRow)
	return theme.BoxStyle().Render(content)
}

func RenderOllama(models []modules.OllamaModel, theme Theme) string {
	title := theme.TitleStyle().Render("OLLAMA")
	var lines []string

	if len(models) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(theme.Subtext).Render("No models"))
	}

	for _, m := range models {
		icon := lipgloss.NewStyle().Foreground(theme.Success).Render("●")
		if m.Status == "idle" {
			icon = lipgloss.NewStyle().Foreground(theme.Subtext).Render("○")
		}
		
		status := lipgloss.NewStyle().Foreground(theme.Subtext).Render(m.Status)
		lines = append(lines, fmt.Sprintf("%s %-12s %s", icon, m.Name, status))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, title, lipgloss.JoinVertical(lipgloss.Left, lines...))
	return theme.BoxStyle().Render(content)
}
