package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os/exec"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type DomainInfo struct {
	ID    string
	Name  string
	MemGB string
	VCPUs string
	State string
}

type XenSnapshot struct {
	Host    string
	XenVer  string
	PCPUs   int
	UsedGB  float64
	TotalGB float64
	Domains []DomainInfo
}

type tickMsg time.Time

type model struct {
	interval time.Duration
	mock     bool
	snap     XenSnapshot
	errMsg   string
	width    int
}

func renderBar(pct float64, width int) string {
	if width <= 0 {
		return ""
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int((pct / 100.0) * float64(width))
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func padCell(s string, width int, alignRight bool) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	pad := strings.Repeat(" ", width-w)
	if alignRight {
		return pad + s
	}
	return s + pad
}

func runCmd(name string, args ...string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("%s not found in PATH", name)
	}
	out, err := exec.Command(path, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s failed: %w", name, err)
	}
	return string(out), nil
}

func collectXen(mock bool) (XenSnapshot, error) {
	if mock {
		totalMB := 65536.0
		freeMB := 12000.0 + rand.Float64()*16000.0
		usedGB := (totalMB - freeMB) / 1024.0
		totalGB := totalMB / 1024.0
		return XenSnapshot{
			Host:    "xen-host-01",
			XenVer:  "4.19",
			PCPUs:   16,
			UsedGB:  usedGB,
			TotalGB: totalGB,
			Domains: []DomainInfo{
				{ID: "0", Name: "Domain-0", MemGB: "4.00", VCPUs: "4", State: "r-----"},
				{ID: "1", Name: "app-web-01", MemGB: "16.00", VCPUs: "8", State: "-b----"},
				{ID: "2", Name: "db-replica", MemGB: "24.00", VCPUs: "8", State: "r-----"},
			},
		}, nil
	}

	infoOut, err := runCmd("xl", "info")
	if err != nil {
		return XenSnapshot{}, err
	}
	listOut, err := runCmd("xl", "list")
	if err != nil {
		return XenSnapshot{}, err
	}

	snap := XenSnapshot{
		Host:   "unknown",
		XenVer: "?",
	}
	var major, minor string
	var totalMB, freeMB float64

	for _, line := range strings.Split(infoOut, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		switch k {
		case "host":
			snap.Host = v
		case "xen_major":
			major = v
		case "xen_minor":
			minor = v
		case "nr_cpus":
			if n, e := strconv.Atoi(v); e == nil {
				snap.PCPUs = n
			}
		case "total_memory":
			if f, e := strconv.ParseFloat(v, 64); e == nil {
				totalMB = f
			}
		case "free_memory":
			if f, e := strconv.ParseFloat(v, 64); e == nil {
				freeMB = f
			}
		}
	}
	if major != "" || minor != "" {
		snap.XenVer = fmt.Sprintf("%s.%s", major, minor)
	}
	if totalMB > 0 {
		snap.TotalGB = totalMB / 1024.0
		if freeMB >= 0 && freeMB <= totalMB {
			snap.UsedGB = (totalMB - freeMB) / 1024.0
		}
	}

	lines := strings.Split(strings.TrimSpace(listOut), "\n")
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		memGBStr := fields[2]
		if mb, e := strconv.ParseFloat(fields[2], 64); e == nil {
			memGBStr = fmt.Sprintf("%.2f", mb/1024.0)
		}
		snap.Domains = append(snap.Domains, DomainInfo{
			ID:    fields[0],
			Name:  fields[1],
			MemGB: memGBStr,
			VCPUs: fields[3],
			State: fields[4],
		})
	}

	return snap, nil
}

func doTick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return doTick(m.interval)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tickMsg:
		snap, err := collectXen(m.mock)
		if err != nil {
			m.errMsg = err.Error()
		} else {
			m.errMsg = ""
			m.snap = snap
		}
		return m, doTick(m.interval)
	}
	return m, nil
}

func (m model) View() string {
	panelWidth := 72
	if m.width > 6 {
		panelWidth = m.width - 2
	}

	hostStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("6")).
		Width(panelWidth).
		Padding(0, 1)

	memStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("3")).
		Width(panelWidth).
		Padding(0, 1)

	domStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("4")).
		Width(panelWidth).
		Padding(0, 1)

	hostBox := hostStyle.Render(fmt.Sprintf(
		"Host & CPU\nHost: %s   Xen: %s   pCPUs: %d",
		m.snap.Host, m.snap.XenVer, m.snap.PCPUs,
	))

	memPct := 0.0
	if m.snap.TotalGB > 0 {
		memPct = (m.snap.UsedGB / m.snap.TotalGB) * 100.0
	}
	// Account for left/right border (2), horizontal padding (2), label "Mem:  [" (7), and "]" (1).
	barWidth := panelWidth - 12
	if barWidth < 10 {
		barWidth = 10
	}
	bar := renderBar(memPct, barWidth)
	memBox := memStyle.Render(fmt.Sprintf(
		"Host Memory (GB)\nUsed: %.2f GB / %.2f GB (%.1f%%)\nMem:  [%s]",
		m.snap.UsedGB, m.snap.TotalGB, memPct, bar,
	))

	const colGap = 2
	wID := lipgloss.Width("ID")
	wName := lipgloss.Width("NAME")
	wMem := lipgloss.Width("MEM (GB)")
	wVCPU := lipgloss.Width("VCPUS")
	wState := lipgloss.Width("STATE")

	for _, d := range m.snap.Domains {
		if w := lipgloss.Width(d.ID); w > wID {
			wID = w
		}
		if w := lipgloss.Width(d.Name); w > wName {
			wName = w
		}
		if w := lipgloss.Width(d.MemGB); w > wMem {
			wMem = w
		}
		if w := lipgloss.Width(d.VCPUs); w > wVCPU {
			wVCPU = w
		}
		if w := lipgloss.Width(d.State); w > wState {
			wState = w
		}
	}

	gap := strings.Repeat(" ", colGap)
	header := strings.Join([]string{
		padCell("ID", wID, false),
		padCell("NAME", wName, false),
		padCell("MEM (GB)", wMem, true),
		padCell("VCPUS", wVCPU, true),
		padCell("STATE", wState, false),
	}, gap)

	var rows strings.Builder
	rows.WriteString(header + "\n")
	rows.WriteString(strings.Repeat("-", lipgloss.Width(header)) + "\n")
	if m.errMsg != "" {
		rows.WriteString("Error: " + m.errMsg + "\n")
	} else {
		for _, d := range m.snap.Domains {
			line := strings.Join([]string{
				padCell(d.ID, wID, false),
				padCell(d.Name, wName, false),
				padCell(d.MemGB, wMem, true),
				padCell(d.VCPUs, wVCPU, true),
				padCell(d.State, wState, false),
			}, gap)
			rows.WriteString(line + "\n")
		}
	}
	rows.WriteString("\nPress q or Ctrl+C to quit")

	domBox := domStyle.Render("Domains\n" + rows.String())
	return lipgloss.JoinVertical(lipgloss.Left, hostBox, memBox, domBox)
}

func main() {
	intervalSec := flag.Float64("i", 1.0, "Refresh interval in seconds")
	mock := flag.Bool("mock", false, "Use simulated Xen data")
	flag.Parse()

	if *intervalSec < 0.2 {
		*intervalSec = 0.2
	}

	initSnap, err := collectXen(*mock)
	m := model{
		interval: time.Duration(*intervalSec * float64(time.Second)),
		mock:     *mock,
		snap:     initSnap,
		width:    74,
	}
	if err != nil {
		m.errMsg = err.Error()
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running TUI:", err)
	}
}
