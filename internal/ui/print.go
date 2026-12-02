package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"

	"sir/internal/styles"
	"sir/internal/types"
)

func PrintOneShot(targetPath string, cfg types.ScanConfig, res types.ScanResult) {
	width, _, _ := term.GetSize(os.Stdout.Fd())
	printLine := func(line string) {
		if width > 0 {
			line = ansi.Hardwrap(line, width, true)
		}
		fmt.Println(line)
	}

	fmt.Println()
	printLine(styles.Cyan("  🐳  SIR - Service Inspector Reporter"))
	fmt.Println()
	printLine(fmt.Sprintf("  %s %s", styles.Bold("Scanning:"), styles.Dim(targetPath)))
	fmt.Println()

	if len(res.Rows) == 0 {
		printLine(styles.Yellow("  No docker-compose files found"))
		return
	}

	fmt.Println(renderOneShot(res.Rows, cfg, width))
	fmt.Println()
	printLine(fmt.Sprintf("  %s %d   %s   %s",
		styles.Bold("Total:"), res.Total,
		styles.Green("● Running: %d", res.Run),
		styles.Red("○ Stopped: %d", res.Stop),
	))
}

func renderOneShot(rows []types.Row, cfg types.ScanConfig, width int) string {
	t := table.NewWriter()
	hdr := table.Row{"#", "Folder", "Compose File", "Service", "Container ID", "Uptime", "Status"}
	if cfg.Technical {
		hdr = append(hdr, "Image", "Ports")
	}
	t.AppendHeader(hdr)
	folderWidth := len("Folder")
	for _, r := range rows {
		t.AppendRow(buildTableRow(r, cfg))
		folderWidth = max(folderWidth, text.LongestLineLen(r.Folder))
	}
	style := table.StyleLight
	style.Color.Header = text.Colors{text.FgCyan, text.Bold}
	style.Color.Border = text.Colors{text.FgHiBlack}
	style.Color.Separator = text.Colors{text.FgHiBlack}
	t.SetStyle(style)
	t.Style().Options.SeparateRows = false
	rendered := t.Render()
	if width <= 0 {
		return rendered
	}
	overflow := text.LongestLineLen(rendered) - width
	if overflow <= 0 {
		return rendered
	}

	// Keep file, service and status intact. Preserve full folder paths on request.
	if limit := folderWidth - overflow; !cfg.FullPath && limit >= 14 {
		t.SetColumnConfigs([]table.ColumnConfig{
			{Number: 2, WidthMax: limit, WidthMaxEnforcer: shortenFolder},
		})
		rendered = t.Render()
		if text.LongestLineLen(rendered) <= width {
			return rendered
		}
	}

	var out strings.Builder
	for i, r := range rows {
		if i > 0 {
			out.WriteString("\n\n")
		}
		fmt.Fprintf(&out, "%d. %s  %s\n   %s\n   %s | %s | %s",
			r.Num, r.Service, statusText(r), styles.Cyan(r.Folder),
			r.Compose, r.ContainerID, r.Uptime)
		if cfg.Technical {
			fmt.Fprintf(&out, "\n   Image: %s\n   Ports: %s", r.Image, r.Ports)
		}
	}
	return ansi.Hardwrap(out.String(), width, true)
}

func shortenFolder(folder string, limit int) string {
	width := ansi.StringWidth(folder)
	if width <= limit {
		return folder
	}
	suffix := (limit - 1) / 2
	return ansi.Truncate(folder, limit-suffix, "…") + ansi.TruncateLeft(folder, width-suffix, "")
}
