package core

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// FindHeadlessChrome locates a local Chrome/Chromium/Brave binary for 0-token screenshot capture.
func FindHeadlessChrome() string {
	if env := os.Getenv("LOOM_CHROME_BIN"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// CapturePrototypeScreenshots renders 360/768/1280 PNG screenshots of the mission's
// HTML prototype so the critic can inspect rendered pixels instead of HTML text alone.
// Returns the number of captured images (0 if no headless browser is available).
func CapturePrototypeScreenshots(ctx context.Context, vaultPath, missionID string) int {
	if vaultPath == "" || missionID == "" {
		return 0
	}
	bin := FindHeadlessChrome()
	if bin == "" {
		return 0
	}
	htmlPath := filepath.Join(vaultPath, "30-design", missionID+"-prototype.html")
	if _, err := os.Stat(htmlPath); err != nil {
		return 0
	}
	outDir := filepath.Join(vaultPath, "30-design", missionID+"-screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 0
	}
	viewports := []struct {
		name string
		size string
	}{
		{"mobile-360.png", "360,800"},
		{"tablet-768.png", "768,1024"},
		{"desktop-1280.png", "1280,800"},
	}
	captured := 0
	url := "file://" + htmlPath
	for _, vp := range viewports {
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		outFile := filepath.Join(outDir, vp.name)
		cmd := exec.CommandContext(cctx, bin,
			"--headless=new",
			"--disable-gpu",
			"--hide-scrollbars",
			fmt.Sprintf("--window-size=%s", vp.size),
			fmt.Sprintf("--screenshot=%s", outFile),
			url,
		)
		err := cmd.Run()
		cancel()
		if err == nil {
			if info, serr := os.Stat(outFile); serr == nil && info.Size() > 0 {
				captured++
			}
		}
	}
	return captured
}
