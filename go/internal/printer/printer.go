package printer

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"time"

	"github.com/md-adil/jiq/go/pkg/file"
	"github.com/olekukonko/tablewriter"
)

type Printer struct{}

func New() *Printer {
	return &Printer{}
}

func (p *Printer) Print(data interface{}, format string) error {
	// Auto-detect file lists and default to table format
	if fileList, ok := data.(*file.List); ok && format == "" {
		return p.printFileTable(fileList)
	}

	// Check if data contains file info after JSON conversion
	if format == "" {
		if p.isFileListData(data) {
			return p.printTable(data)
		}
	}

	switch format {
	case "table":
		return p.printTable(data)
	default:
		return p.printJSON(data)
	}
}

func (p *Printer) isFileListData(data interface{}) bool {
	if m, ok := data.(map[string]interface{}); ok {
		if files, hasFiles := m["files"]; hasFiles {
			if filesSlice, ok := files.([]interface{}); ok && len(filesSlice) > 0 {
				// Check if first item looks like a file info object
				if firstFile, ok := filesSlice[0].(map[string]interface{}); ok {
					_, hasBase := firstFile["base"]
					_, hasType := firstFile["type"]
					_, hasIsDir := firstFile["isDirectory"]
					return hasBase && hasType && hasIsDir
				}
			}
		}
	}
	return false
}

func (p *Printer) printJSON(data interface{}) error {
	bytes, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return err
	}
	fmt.Println(string(bytes))
	return nil
}

func (p *Printer) printTable(data interface{}) error {
	// Handle FileList specially
	if fileList, ok := data.(*file.List); ok {
		return p.printFileTable(fileList)
	}

	// Handle file list data after JSON conversion
	if p.isFileListData(data) {
		return p.printFileTableFromJSON(data)
	}

	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Slice {
		return p.printJSON(data)
	}

	if v.Len() == 0 {
		fmt.Println("(empty)")
		return nil
	}

	// Get the first element to determine structure
	firstElem := v.Index(0).Interface()
	firstValue := reflect.ValueOf(firstElem)

	if firstValue.Kind() == reflect.Map {
		return p.printMapSliceTable(data)
	}

	// For other types, convert to JSON table
	return p.printGenericTable(data)
}

func (p *Printer) printFileTable(fileList *file.List) error {
	if len(fileList.Files) == 0 {
		fmt.Println("(empty)")
		return nil
	}

	// Check if terminal supports colors
	supportsColor := p.supportsColor()

	table := tablewriter.NewWriter(os.Stdout)

	// Enhanced headers with icons and more info
	headers := []string{"", "name", "type", "size", "modified"}
	table.SetHeader(headers)

	// Configure table appearance
	table.SetBorder(true)
	table.SetRowSeparator("-")
	table.SetCenterSeparator("|")
	table.SetColumnSeparator("|")
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	// Add summary if streamed
	if fileList.Streamed {
		fmt.Printf("Showing %d of %d items\n", len(fileList.Files), fileList.Total)
	}

	for _, f := range fileList.Files {
		name := f.Base
		if supportsColor {
			name = f.GetColoredName()
		}

		row := []string{
			f.GetIcon(),
			name,
			f.GetType(),
			f.GetSize(),
			p.formatTime(f.Modified),
		}
		table.Append(row)
	}

	table.Render()

	// Show total count
	if len(fileList.Files) > 0 {
		fmt.Printf("\nTotal: %d items\n", len(fileList.Files))
	}

	return nil
}

func (p *Printer) supportsColor() bool {
	// Check if stdout is a terminal and supports colors
	if fi, err := os.Stdout.Stat(); err == nil {
		return (fi.Mode() & os.ModeCharDevice) != 0
	}
	return false
}

func (p *Printer) formatTime(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Hour:
		return fmt.Sprintf("%dm ago", int(diff.Minutes()))
	case diff < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(diff.Hours()))
	case diff < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(diff.Hours()/24))
	case diff < 30*24*time.Hour:
		return fmt.Sprintf("%dw ago", int(diff.Hours()/(24*7)))
	case diff < 365*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(diff.Hours()/(24*30)))
	default:
		return fmt.Sprintf("%dy ago", int(diff.Hours()/(24*365)))
	}
}

func (p *Printer) printFileTableFromJSON(data interface{}) error {
	m := data.(map[string]interface{})
	files := m["files"].([]interface{})

	if len(files) == 0 {
		fmt.Println("(empty)")
		return nil
	}

	// Check if terminal supports colors
	supportsColor := p.supportsColor()

	table := tablewriter.NewWriter(os.Stdout)

	// Enhanced headers with icons and more info
	headers := []string{"", "name", "type", "size", "modified"}
	table.SetHeader(headers)

	// Configure table appearance
	table.SetBorder(true)
	table.SetRowSeparator("-")
	table.SetCenterSeparator("|")
	table.SetColumnSeparator("|")
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	// Add summary if streamed
	if streamed, ok := m["streamed"].(bool); ok && streamed {
		if total, ok := m["total"].(float64); ok {
			fmt.Printf("Showing %d of %.0f items\n", len(files), total)
		}
	}

	for _, fileData := range files {
		fileMap := fileData.(map[string]interface{})

		name := p.getStringValue(fileMap, "base")
		fileType := p.getStringValue(fileMap, "type")
		size := p.getFileSizeFromJSON(fileMap)
		modified := p.getTimeFromJSON(fileMap, "modified")
		icon := p.getIconFromType(fileType, p.getBoolValue(fileMap, "isDirectory"))

		// Apply coloring if supported
		if supportsColor {
			name = p.colorFileName(name, fileType, p.getBoolValue(fileMap, "isDirectory"), p.getBoolValue(fileMap, "isHidden"))
		}

		row := []string{
			icon,
			name,
			fileType,
			size,
			p.formatTime(modified),
		}
		table.Append(row)
	}

	table.Render()

	// Show total count
	if len(files) > 0 {
		fmt.Printf("\nTotal: %d items\n", len(files))
	}

	return nil
}

func (p *Printer) getStringValue(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func (p *Printer) getBoolValue(m map[string]interface{}, key string) bool {
	if val, ok := m[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func (p *Printer) getFileSizeFromJSON(m map[string]interface{}) string {
	if p.getBoolValue(m, "isDirectory") {
		return "--"
	}

	// Try different numeric types
	if sizeVal, ok := m["size"]; ok {
		switch v := sizeVal.(type) {
		case float64:
			return p.formatFileSize(int64(v))
		case int64:
			return p.formatFileSize(v)
		case int:
			return p.formatFileSize(int64(v))
		}
	}
	return "0 B"
}

func (p *Printer) getTimeFromJSON(m map[string]interface{}, key string) time.Time {
	if val, ok := m[key]; ok {
		if timeStr, ok := val.(string); ok {
			if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
				return t
			}
		}
	}
	return time.Now()
}

func (p *Printer) getIconFromType(fileType string, isDir bool) string {
	if isDir {
		return "📁"
	}

	switch fileType {
	case "executable":
		return "⚡"
	case "archive":
		return "📦"
	case "image":
		return "🖼️"
	case "video":
		return "🎥"
	case "audio":
		return "🎵"
	case "document":
		return "📄"
	case "code":
		return "💻"
	case "config":
		return "⚙️"
	case "data":
		return "💾"
	default:
		return "📄"
	}
}

func (p *Printer) colorFileName(name, fileType string, isDir, isHidden bool) string {
	var colorCode string

	if isDir {
		colorCode = "\033[34m" // Blue
	} else {
		switch fileType {
		case "executable":
			colorCode = "\033[32m" // Green
		case "archive":
			colorCode = "\033[31m" // Red
		case "image", "video", "audio":
			colorCode = "\033[35m" // Magenta
		case "document":
			colorCode = "\033[33m" // Yellow
		case "code":
			colorCode = "\033[32m" // Green
		case "config":
			colorCode = "\033[33m" // Yellow
		case "data":
			colorCode = "\033[37m" // White
		default:
			colorCode = "\033[0m" // Reset/default
		}
	}

	resetCode := "\033[0m"

	if isHidden {
		name = "\033[2m" + name + resetCode // Dim for hidden files
	}

	return colorCode + name + resetCode
}

func (p *Printer) formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func (p *Printer) printMapSliceTable(data interface{}) error {
	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Slice || v.Len() == 0 {
		return p.printJSON(data)
	}

	// Get all unique keys from all maps
	keySet := make(map[string]bool)
	var maps []map[string]interface{}

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		if m, ok := item.(map[string]interface{}); ok {
			maps = append(maps, m)
			for key := range m {
				keySet[key] = true
			}
		}
	}

	if len(maps) == 0 {
		return p.printJSON(data)
	}

	// Convert keys to slice
	var keys []string
	for key := range keySet {
		keys = append(keys, key)
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(append([]string{"(index)"}, keys...))
	table.SetBorder(true)

	for i, m := range maps {
		row := []string{strconv.Itoa(i)}
		for _, key := range keys {
			if value, exists := m[key]; exists {
				row = append(row, fmt.Sprintf("%v", value))
			} else {
				row = append(row, "")
			}
		}
		table.Append(row)
	}

	table.Render()
	return nil
}

func (p *Printer) printGenericTable(data interface{}) error {
	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Slice {
		return p.printJSON(data)
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"(index)", "value"})
	table.SetBorder(true)

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		row := []string{
			strconv.Itoa(i),
			fmt.Sprintf("%v", item),
		}
		table.Append(row)
	}

	table.Render()
	return nil
}