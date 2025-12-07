package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

// Button represents a clickable UI button
type Button struct {
	X, Y, W, H int
	Label      string
	Hovered    bool
	OnClick    func()
}

func (b *Button) Contains(x, y int) bool {
	return x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H
}

func (b *Button) Draw(screen *ebiten.Image) {
	bgColor := color.RGBA{60, 60, 80, 255}
	if b.Hovered {
		bgColor = color.RGBA{80, 80, 120, 255}
	}
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), bgColor, false)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 2, color.RGBA{100, 100, 150, 255}, false)
	ebitenutil.DebugPrintAt(screen, b.Label, b.X+10, b.Y+8)
}

// EventLog stores recent events for debugging
type EventLog struct {
	entries   []string
	maxSize   int
	timestamp []time.Time
}

func NewEventLog(maxSize int) *EventLog {
	return &EventLog{
		entries:   make([]string, 0, maxSize),
		maxSize:   maxSize,
		timestamp: make([]time.Time, 0, maxSize),
	}
}

func (e *EventLog) Add(msg string) {
	now := time.Now()
	entry := fmt.Sprintf("[%s] %s", now.Format("15:04:05.000"), msg)
	e.entries = append(e.entries, entry)
	e.timestamp = append(e.timestamp, now)
	if len(e.entries) > e.maxSize {
		e.entries = e.entries[1:]
		e.timestamp = e.timestamp[1:]
	}
}

func (e *EventLog) Draw(screen *ebiten.Image, x, y int) {
	ebitenutil.DebugPrintAt(screen, "=== Event Log ===", x, y)
	for i, entry := range e.entries {
		ebitenutil.DebugPrintAt(screen, entry, x, y+16+(i*14))
	}
}

// Game implements ebiten.Game interface
type Game struct {
	buttons       []*Button
	monitorBtns   []*Button
	eventLog      *EventLog
	monitors      []*ebiten.MonitorType
	currentMonIdx int

	// Timing controls
	delayBeforeFullscreen  int // ms delay before fullscreen toggle
	delayBeforeMonitorSwap int // ms delay before monitor swap
	delayAfterFullscreen   int // ms delay after fullscreen toggle
	delayAfterMonitorSwap  int // ms delay after monitor swap

	// State tracking
	pendingAction    string
	pendingTime      time.Time
	lastMonitorCheck time.Time
	wasFullscreen    bool
}

func NewGame() *Game {
	g := &Game{
		eventLog:               NewEventLog(15),
		delayBeforeFullscreen:  0,
		delayBeforeMonitorSwap: 0,
		delayAfterFullscreen:   100,
		delayAfterMonitorSwap:  100,
	}

	g.refreshMonitors()
	g.createButtons()
	g.eventLog.Add("Application started")
	g.eventLog.Add(fmt.Sprintf("Found %d monitor(s)", len(g.monitors)))

	return g
}

func (g *Game) refreshMonitors() {
	g.monitors = ebiten.AppendMonitors(nil)
	g.eventLog.Add(fmt.Sprintf("Refreshed monitors: found %d", len(g.monitors)))
}

func (g *Game) createButtons() {
	g.buttons = nil
	g.monitorBtns = nil

	// Window mode button
	g.buttons = append(g.buttons, &Button{
		X: 20, Y: 50, W: 150, H: 30,
		Label: "Window Mode",
		OnClick: func() {
			g.scheduleAction("windowed", g.delayBeforeFullscreen)
		},
	})

	// Fullscreen mode button
	g.buttons = append(g.buttons, &Button{
		X: 180, Y: 50, W: 150, H: 30,
		Label: "Fullscreen Mode",
		OnClick: func() {
			g.scheduleAction("fullscreen", g.delayBeforeFullscreen)
		},
	})

	// Refresh monitors button
	g.buttons = append(g.buttons, &Button{
		X: 340, Y: 50, W: 150, H: 30,
		Label: "Refresh Monitors",
		OnClick: func() {
			g.refreshMonitors()
			g.createButtons()
		},
	})

	// Timing control buttons
	// Delay before fullscreen
	g.buttons = append(g.buttons, &Button{
		X: 20, Y: 100, W: 30, H: 25,
		Label: "-",
		OnClick: func() {
			if g.delayBeforeFullscreen >= 50 {
				g.delayBeforeFullscreen -= 50
			}
			g.eventLog.Add(fmt.Sprintf("Delay before fullscreen: %dms", g.delayBeforeFullscreen))
		},
	})
	g.buttons = append(g.buttons, &Button{
		X: 200, Y: 100, W: 30, H: 25,
		Label: "+",
		OnClick: func() {
			g.delayBeforeFullscreen += 50
			g.eventLog.Add(fmt.Sprintf("Delay before fullscreen: %dms", g.delayBeforeFullscreen))
		},
	})

	// Delay after fullscreen
	g.buttons = append(g.buttons, &Button{
		X: 20, Y: 130, W: 30, H: 25,
		Label: "-",
		OnClick: func() {
			if g.delayAfterFullscreen >= 50 {
				g.delayAfterFullscreen -= 50
			}
			g.eventLog.Add(fmt.Sprintf("Delay after fullscreen: %dms", g.delayAfterFullscreen))
		},
	})
	g.buttons = append(g.buttons, &Button{
		X: 200, Y: 130, W: 30, H: 25,
		Label: "+",
		OnClick: func() {
			g.delayAfterFullscreen += 50
			g.eventLog.Add(fmt.Sprintf("Delay after fullscreen: %dms", g.delayAfterFullscreen))
		},
	})

	// Delay before monitor swap
	g.buttons = append(g.buttons, &Button{
		X: 20, Y: 160, W: 30, H: 25,
		Label: "-",
		OnClick: func() {
			if g.delayBeforeMonitorSwap >= 50 {
				g.delayBeforeMonitorSwap -= 50
			}
			g.eventLog.Add(fmt.Sprintf("Delay before monitor swap: %dms", g.delayBeforeMonitorSwap))
		},
	})
	g.buttons = append(g.buttons, &Button{
		X: 200, Y: 160, W: 30, H: 25,
		Label: "+",
		OnClick: func() {
			g.delayBeforeMonitorSwap += 50
			g.eventLog.Add(fmt.Sprintf("Delay before monitor swap: %dms", g.delayBeforeMonitorSwap))
		},
	})

	// Delay after monitor swap
	g.buttons = append(g.buttons, &Button{
		X: 20, Y: 190, W: 30, H: 25,
		Label: "-",
		OnClick: func() {
			if g.delayAfterMonitorSwap >= 50 {
				g.delayAfterMonitorSwap -= 50
			}
			g.eventLog.Add(fmt.Sprintf("Delay after monitor swap: %dms", g.delayAfterMonitorSwap))
		},
	})
	g.buttons = append(g.buttons, &Button{
		X: 200, Y: 190, W: 30, H: 25,
		Label: "+",
		OnClick: func() {
			g.delayAfterMonitorSwap += 50
			g.eventLog.Add(fmt.Sprintf("Delay after monitor swap: %dms", g.delayAfterMonitorSwap))
		},
	})

	// Monitor selection buttons
	for i, mon := range g.monitors {
		idx := i
		w, h := mon.Size()
		name := mon.Name()
		if name == "" {
			name = fmt.Sprintf("Monitor %d", i+1)
		}
		label := fmt.Sprintf("%s (%dx%d)", name, w, h)
		if len(label) > 30 {
			label = label[:30] + "..."
		}

		btn := &Button{
			X: 20, Y: 240 + (i * 35), W: 350, H: 30,
			Label: label,
			OnClick: func() {
				g.scheduleAction(fmt.Sprintf("monitor_%d", idx), g.delayBeforeMonitorSwap)
			},
		}
		g.monitorBtns = append(g.monitorBtns, btn)
	}

	// Combined actions - fullscreen on specific monitor
	for i := range g.monitors {
		idx := i
		btn := &Button{
			X: 380, Y: 240 + (i * 35), W: 180, H: 30,
			Label: fmt.Sprintf("Fullscreen Mon %d", i+1),
			OnClick: func() {
				g.scheduleAction(fmt.Sprintf("fullscreen_monitor_%d", idx), g.delayBeforeMonitorSwap)
			},
		}
		g.monitorBtns = append(g.monitorBtns, btn)
	}
}

func (g *Game) scheduleAction(action string, delayMs int) {
	if delayMs <= 0 {
		g.executeAction(action)
		return
	}
	g.pendingAction = action
	g.pendingTime = time.Now().Add(time.Duration(delayMs) * time.Millisecond)
	g.eventLog.Add(fmt.Sprintf("Scheduled: %s in %dms", action, delayMs))
}

func (g *Game) executeAction(action string) {
	g.eventLog.Add(fmt.Sprintf("Executing: %s", action))

	switch action {
	case "windowed":
		ebiten.SetFullscreen(false)
		g.eventLog.Add("Set windowed mode")

	case "fullscreen":
		ebiten.SetFullscreen(true)
		g.eventLog.Add("Set fullscreen mode")

	default:
		// Check for monitor switch
		var monIdx int
		if _, err := fmt.Sscanf(action, "monitor_%d", &monIdx); err == nil {
			if monIdx >= 0 && monIdx < len(g.monitors) {
				ebiten.SetMonitor(g.monitors[monIdx])
				g.currentMonIdx = monIdx
				g.eventLog.Add(fmt.Sprintf("Switched to monitor %d: %s", monIdx+1, g.monitors[monIdx].Name()))
			}
		}

		// Check for fullscreen on specific monitor
		if _, err := fmt.Sscanf(action, "fullscreen_monitor_%d", &monIdx); err == nil {
			if monIdx >= 0 && monIdx < len(g.monitors) {
				// First set the monitor, then fullscreen
				g.eventLog.Add(fmt.Sprintf("Setting monitor %d then fullscreen", monIdx+1))
				ebiten.SetMonitor(g.monitors[monIdx])
				g.currentMonIdx = monIdx

				// Schedule fullscreen after monitor swap delay
				if g.delayAfterMonitorSwap > 0 {
					go func() {
						time.Sleep(time.Duration(g.delayAfterMonitorSwap) * time.Millisecond)
						ebiten.SetFullscreen(true)
						g.eventLog.Add("Fullscreen enabled after delay")
					}()
				} else {
					ebiten.SetFullscreen(true)
					g.eventLog.Add("Fullscreen enabled immediately")
				}
			}
		}
	}
}

func (g *Game) Update() error {
	// Check for pending actions
	if g.pendingAction != "" && time.Now().After(g.pendingTime) {
		action := g.pendingAction
		g.pendingAction = ""
		g.executeAction(action)
	}

	// Track fullscreen state changes
	isFullscreen := ebiten.IsFullscreen()
	if isFullscreen != g.wasFullscreen {
		if isFullscreen {
			g.eventLog.Add("Fullscreen state: ON")
		} else {
			g.eventLog.Add("Fullscreen state: OFF")
		}
		g.wasFullscreen = isFullscreen
	}

	// Periodically check for monitor changes
	if time.Since(g.lastMonitorCheck) > time.Second {
		g.lastMonitorCheck = time.Now()
		newMonitors := ebiten.AppendMonitors(nil)
		if len(newMonitors) != len(g.monitors) {
			g.eventLog.Add(fmt.Sprintf("Monitor count changed: %d -> %d", len(g.monitors), len(newMonitors)))
			g.monitors = newMonitors
			g.createButtons()
		}
	}

	// Handle mouse input
	mx, my := ebiten.CursorPosition()

	// Update button hover states
	for _, btn := range g.buttons {
		btn.Hovered = btn.Contains(mx, my)
	}
	for _, btn := range g.monitorBtns {
		btn.Hovered = btn.Contains(mx, my)
	}

	// Handle clicks
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		for _, btn := range g.buttons {
			if btn.Contains(mx, my) && btn.OnClick != nil {
				btn.OnClick()
			}
		}
		for _, btn := range g.monitorBtns {
			if btn.Contains(mx, my) && btn.OnClick != nil {
				btn.OnClick()
			}
		}
	}

	// Keyboard shortcuts
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
		g.eventLog.Add("Toggled fullscreen (F key)")
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
			g.eventLog.Add("Exited fullscreen (Escape)")
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.refreshMonitors()
		g.createButtons()
	}

	// Number keys to switch monitors
	for i := 0; i < len(g.monitors) && i < 9; i++ {
		key := ebiten.Key(int(ebiten.Key1) + i)
		if inpututil.IsKeyJustPressed(key) {
			ebiten.SetMonitor(g.monitors[i])
			g.currentMonIdx = i
			g.eventLog.Add(fmt.Sprintf("Switched to monitor %d (key)", i+1))
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{30, 30, 40, 255})

	// Title
	ebitenutil.DebugPrintAt(screen, "Ebiten Wayland Multi-Monitor Test", 20, 10)

	// Current state info
	currentMon := ebiten.Monitor()
	monName := "Unknown"
	monW, monH := 0, 0
	if currentMon != nil {
		monName = currentMon.Name()
		monW, monH = currentMon.Size()
	}

	stateInfo := fmt.Sprintf("Fullscreen: %v | Current Monitor: %s (%dx%d) | FPS: %.1f | TPS: %.1f",
		ebiten.IsFullscreen(), monName, monW, monH, ebiten.ActualFPS(), ebiten.ActualTPS())
	ebitenutil.DebugPrintAt(screen, stateInfo, 20, 30)

	// Draw buttons
	for _, btn := range g.buttons {
		btn.Draw(screen)
	}
	for _, btn := range g.monitorBtns {
		btn.Draw(screen)
	}

	// Timing labels
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Delay BEFORE fullscreen: %dms", g.delayBeforeFullscreen), 55, 105)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Delay AFTER fullscreen:  %dms", g.delayAfterFullscreen), 55, 135)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Delay BEFORE mon swap:   %dms", g.delayBeforeMonitorSwap), 55, 165)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Delay AFTER mon swap:    %dms", g.delayAfterMonitorSwap), 55, 195)

	// Pending action indicator
	if g.pendingAction != "" {
		remaining := time.Until(g.pendingTime).Milliseconds()
		if remaining > 0 {
			ebitenutil.DebugPrintAt(screen, fmt.Sprintf("PENDING: %s in %dms", g.pendingAction, remaining), 400, 100)
		}
	}

	// Event log
	g.eventLog.Draw(screen, 20, 420)

	// Help text
	helpY := screenHeight - 40
	ebitenutil.DebugPrintAt(screen, "Keys: F=Toggle Fullscreen | Escape=Exit Fullscreen | R=Refresh Monitors | 1-9=Switch Monitor", 20, helpY)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Ebiten Wayland Multi-Monitor Test")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game := NewGame()

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
