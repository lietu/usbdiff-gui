package main

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/labstack/gommon/log"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const pollInterval = time.Millisecond * 250

type row struct {
	Change string `json:"change"`
	Time   int64  `json:"time"`
	Device string `json:"device"`
}

// App struct
type App struct {
	ctx      context.Context
	devices  []string
	exitChan chan bool
}

func getTimestamp() int64 {
	return time.Now().UTC().UnixNano() / 1e6
}

func getDevices() []string {
	cmd := exec.Command("lsusb")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		log.Error("Got error trying to get devices", err)
	}

	return strings.Split(strings.TrimSpace(out.String()), "\n")
}

func contains(list []string, item string) bool {
	for _, item2 := range list {
		if item == item2 {
			return true
		}
	}

	return false
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		devices:  []string{},
		exitChan: make(chan bool),
	}
}

func (a *App) checkDevices() {
	// Get current time and current device list
	time := getTimestamp()
	currentDevices := getDevices()

	var newLines []string  // Lines that didn't exist before
	var oldLines []string  // Lines that existed before
	var lostLines []string // Lines that no longer exist

	// Go through current list, figure out if they're new, or existing
	for _, line := range currentDevices {
		if contains(a.devices, line) {
			oldLines = append(oldLines, line)
		} else {
			newLines = append(newLines, line)
		}
	}

	// Go through old devices, figure out which no longer exist
	for _, line := range a.devices {
		if !contains(oldLines, line) {
			lostLines = append(lostLines, line)
		}
	}

	// Send events for new devices
	for _, newDevice := range newLines {
		// log.Printf("New device: %s", newDevice)
		runtime.EventsEmit(a.ctx, "addRow", row{
			Change: "add",
			Time:   time,
			Device: newDevice,
		})
	}

	// Send events for removed devices
	for _, lostDevice := range lostLines {
		// log.Printf("Lost device: %s", lostDevice)
		runtime.EventsEmit(a.ctx, "addRow", row{
			Change: "remove",
			Time:   time,
			Device: lostDevice,
		})
	}

	a.devices = currentDevices
}

func (a *App) runMonitor() {
	for {
		select {
		case <-time.After(pollInterval):
			a.checkDevices()
		case <-a.exitChan:
			return
		}
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.devices = getDevices()
	go a.runMonitor()
}

// shutdown is called when the app exits
func (a *App) shutdown(ctx context.Context) {
	a.ctx = ctx
	a.exitChan <- true
}

// GetInitialData is to request initial device list
func (a *App) GetInitialData() {
	var data []row
	for _, device := range a.devices {
		data = append(data, row{
			Change: "",
			Time:   0,
			Device: device,
		})
	}

	runtime.EventsEmit(a.ctx, "setData", data)
}
