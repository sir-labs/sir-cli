package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/jedib0t/go-pretty/v6/text"

	"sir/internal/types"
)

func TestRenderOneShotFitsTerminal(t *testing.T) {
	const folder = "sir-worker-workstation-ถอดเสียง-transcribe-live-workstation"
	rows := []types.Row{{Num: 1, Folder: folder, Compose: "compose.yaml",
		Service: "worker", ContainerID: "a11c18b8df63", Uptime: "2d:17h:15m:34s",
		Image: "registry.example.com/sir/image:tag", Ports: "8080/tcp"}}
	full := renderOneShot(rows, types.ScanConfig{}, 0)
	fullWidth := text.LongestLineLen(full)
	for _, tc := range []struct {
		name     string
		width    int
		cfg      types.ScanConfig
		contains []string
	}{
		{"wide", fullWidth + 10, types.ScanConfig{}, []string{"┌", folder}},
		{"shrink folder", fullWidth - 10, types.ScanConfig{}, []string{"┌", "…", "-workstation", "compose.yaml"}},
		{"narrow", 80, types.ScanConfig{Technical: true}, []string{folder, "Image:", "8080/tcp"}},
		{"full path", fullWidth - 10, types.ScanConfig{FullPath: true}, []string{folder, "compose.yaml"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ansi.Strip(renderOneShot(rows, tc.cfg, tc.width))
			for _, line := range strings.Split(got, "\n") {
				if w := ansi.StringWidth(line); w > tc.width {
					t.Errorf("line is %d columns wide, want at most %d: %q", w, tc.width, line)
				}
			}
			for _, want := range append(tc.contains, "worker", "running") {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in output:\n%s", want, got)
				}
			}
		})
	}
}
