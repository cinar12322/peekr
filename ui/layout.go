package ui

import (
	"fmt"
	"time"

	"peekr/modules"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TickMsg time.Time

type Model struct {
	Config    *Config
	Theme     Theme
	CPU       modules.CPUStats
	Memory    modules.MemoryStats
	Disk      modules.DiskStats
	Network   modules.NetworkStats
	Docker    []modules.Container
	Ollama    []modules.OllamaModel
	Tasks     []modules.Task
	
	// Task interaction
	TextInput   textinput.Model
	AddingTask  bool
	TaskCursor  int
	
	lastRX    uint64
	lastTX    uint64
	lastCheck time.Time
}

type Config struct {
	Refresh time.Duration
	Widgets struct {
		CPU     bool
		Memory  bool
		Disk    bool
		Network bool
		Docker  bool
		Ollama  bool
		Tasks   bool
	}
	ThemeName string
}

func NewModel(cfg *Config) Model {
	ti := textinput.New()
	ti.Placeholder = "New task..."
	ti.CharLimit = 50
	ti.Width = 20

	return Model{
		Config:    cfg,
		Theme:     GetTheme(cfg.ThemeName),
		TextInput: ti,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.tick(),
		m.updateStats(),
	)
}

func (m Model) tick() tea.Cmd {
	return tea.Every(m.Config.Refresh, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func (m Model) updateStats() tea.Cmd {
	return func() tea.Msg {
		cpu := modules.GetCPUStats()
		mem := modules.GetMemoryStats()
		disk := modules.GetDiskStats()
		net := modules.GetNetworkStats()
		docker := modules.GetDockerStats()
		ollama := modules.GetOllamaStats()
		tasks, _ := modules.GetTasks()

		// Network speed calculation
		rx, tx, _ := modules.GetNetIOCounters()
		now := time.Now()
		
		// In a real app, we'd store these in the model
		// But since this func returns a msg, we'll send a custom Msg
		return StatsMsg{
			CPU:     cpu,
			Memory:  mem,
			Disk:    disk,
			Network: net,
			Docker:  docker,
			Ollama:  ollama,
			Tasks:   tasks,
			RX:      rx,
			TX:      tx,
			Time:    now,
		}
	}
}

type StatsMsg struct {
	CPU     modules.CPUStats
	Memory  modules.MemoryStats
	Disk    modules.DiskStats
	Network modules.NetworkStats
	Docker  []modules.Container
	Ollama  []modules.OllamaModel
	Tasks   []modules.Task
	RX      uint64
	TX      uint64
	Time    time.Time
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if m.AddingTask {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				desc := m.TextInput.Value()
				if desc != "" {
					modules.AddTask(desc)
					m.AddingTask = false
					m.TextInput.Reset()
					return m, m.updateStats()
				}
			case "esc":
				m.AddingTask = false
				m.TextInput.Reset()
				return m, nil
			}
		}
		m.TextInput, cmd = m.TextInput.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "t":
			m.AddingTask = true
			m.TextInput.Focus()
			return m, textinput.Blink
		case "j", "down":
			if m.TaskCursor < len(m.Tasks)-1 {
				m.TaskCursor++
			}
		case "k", "up":
			if m.TaskCursor > 0 {
				m.TaskCursor--
			}
		case "x", "T":
			if len(m.Tasks) > m.TaskCursor {
				modules.DoneTask(m.Tasks[m.TaskCursor].ID)
				return m, m.updateStats()
			}
		}
	case TickMsg:
		return m, tea.Batch(m.tick(), m.updateStats())
	case StatsMsg:
		// Calculate speed
		if !m.lastCheck.IsZero() {
			dt := msg.Time.Sub(m.lastCheck).Seconds()
			if dt > 0 {
				msg.Network.Download = uint64(float64(msg.RX-m.lastRX) / dt)
				msg.Network.Upload = uint64(float64(msg.TX-m.lastTX) / dt)
			}
		}
		
		m.CPU = msg.CPU
		m.Memory = msg.Memory
		m.Disk = msg.Disk
		m.Network = msg.Network
		m.Docker = msg.Docker
		m.Ollama = msg.Ollama
		m.Tasks = msg.Tasks
		m.lastRX = msg.RX
		m.lastTX = msg.TX
		m.lastCheck = msg.Time
	}
	return m, nil
}

func (m Model) View() string {
	var left, right []string

	if m.Config.Widgets.CPU || m.Config.Widgets.Memory {
		memRender := RenderMemory(m.Memory, m.Theme)
		// Combine them into one box as requested in the draft
		title := m.Theme.TitleStyle().Render("CPU & RAM")
		content := lipgloss.JoinVertical(lipgloss.Left, 
			title,
			fmt.Sprintf("CPU  %3.0f%% %s", m.CPU.Percent, ProgressBar(10, m.CPU.Percent, m.Theme)),
			memRender,
			fmt.Sprintf("GPU  %3.0f%% %s", m.CPU.GPU, ProgressBar(10, m.CPU.GPU, m.Theme)),
			fmt.Sprintf("Temp %3.0f°C", m.CPU.Temp),
		)
		left = append(left, m.Theme.BoxStyle().Render(content))
	}

	if m.Config.Widgets.Network {
		left = append(left, RenderNetwork(m.Network, m.Theme))
	}

	if m.Config.Widgets.Docker {
		right = append(right, RenderDocker(m.Docker, m.Theme))
	}

	if m.Config.Widgets.Ollama {
		right = append(right, RenderOllama(m.Ollama, m.Theme))
	}
	
	if m.Config.Widgets.Tasks {
		tasksRender := RenderTasks(m.Tasks, m.TaskCursor, m.Theme)
		if m.AddingTask {
			title := m.Theme.TitleStyle().Render("ADD TASK")
			inputBox := m.Theme.BoxStyle().Render(lipgloss.JoinVertical(lipgloss.Left, title, m.TextInput.View()))
			// Position input box below tasks or overlay
			right = append(right, tasksRender, inputBox)
		} else {
			right = append(right, tasksRender)
		}
	}

	leftCol := lipgloss.JoinVertical(lipgloss.Left, left...)
	rightCol := lipgloss.JoinVertical(lipgloss.Left, right...)

	view := lipgloss.JoinHorizontal(lipgloss.Top, leftCol, rightCol)
	if m.AddingTask {
		// Just a simple footer if needed
	}
	return view
}
