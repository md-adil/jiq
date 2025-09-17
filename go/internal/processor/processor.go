package processor

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/md-adil/jiq/go/internal/evaluator"
	"github.com/md-adil/jiq/go/internal/parser"
	"github.com/md-adil/jiq/go/internal/printer"
	"github.com/md-adil/jiq/go/pkg/file"
)

type Config struct {
	JSONFlag      bool
	YAMLFlag      bool
	CSVFlag       bool
	HTMLFlag      bool
	FileFlag      bool
	TextFlag      bool
	RecursiveFlag bool
}

type Processor struct {
	parser    *parser.Parser
	evaluator *evaluator.Evaluator
	printer   *printer.Printer
	config    Config
}

func New(config Config) *Processor {
	return &Processor{
		parser:    parser.New(),
		evaluator: evaluator.New(),
		printer:   printer.New(),
		config:    config,
	}
}

func (p *Processor) ReadFromStdin() (interface{}, error) {
	scanner := bufio.NewScanner(os.Stdin)
	var content strings.Builder

	for scanner.Scan() {
		content.WriteString(scanner.Text())
		content.WriteString("\n")
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	data := strings.TrimSuffix(content.String(), "\n")
	fileType := p.determineFileType("", data)
	return p.parser.Parse(data, fileType)
}

func (p *Processor) ReadFromPath(path string) (interface{}, error) {
	// Check if it's a URL
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return p.readFromURL(path)
	}

	// Check if it's a directory or file
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if info.IsDir() {
		return p.readDirectory(path)
	}

	// Read file
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	fileType := p.determineFileType(path, string(content))
	return p.parser.Parse(string(content), fileType)
}

func (p *Processor) readFromURL(url string) (interface{}, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Determine file type from content-type header
	contentType := resp.Header.Get("Content-Type")
	fileType := p.fileTypeFromContentType(contentType)

	return p.parser.Parse(string(content), fileType)
}

func (p *Processor) readDirectory(path string) (interface{}, error) {
	if p.config.RecursiveFlag {
		return p.walkDirectory(path)
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	// For large directories, implement streaming
	const maxFiles = 1000
	var files []file.Info
	totalCount := len(entries)
	isStreamed := totalCount > maxFiles

	limit := totalCount
	if isStreamed {
		limit = maxFiles
	}

	for i, entry := range entries[:limit] {
		info, err := entry.Info()
		if err != nil {
			continue // Skip files we can't stat
		}

		fullPath := filepath.Join(path, entry.Name())
		files = append(files, file.NewInfo(fullPath, info))

		// For very large directories, provide progress feedback
		if isStreamed && i > 0 && i%100 == 0 {
			fmt.Fprintf(os.Stderr, "\rProcessing... %d/%d files", i, limit)
		}
	}

	if isStreamed {
		fmt.Fprintf(os.Stderr, "\rProcessed %d of %d files\n", len(files), totalCount)
		return file.NewStreamedList(files, totalCount), nil
	}

	return file.NewList(files), nil
}

func (p *Processor) walkDirectory(root string) (interface{}, error) {
	var files []file.Info
	const maxFiles = 2000 // Higher limit for recursive mode
	var totalCount int

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		totalCount++

		// Only collect up to maxFiles for display
		if len(files) < maxFiles {
			files = append(files, file.NewInfo(path, info))
		}

		// Provide progress feedback for large recursive scans
		if totalCount > 0 && totalCount%500 == 0 {
			fmt.Fprintf(os.Stderr, "\rScanning... found %d files", totalCount)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if totalCount > maxFiles {
		fmt.Fprintf(os.Stderr, "\rScanned %d files (showing first %d)\n", totalCount, len(files))
		return file.NewStreamedList(files, totalCount), nil
	}

	if totalCount > 500 {
		fmt.Fprintf(os.Stderr, "\rFound %d files\n", totalCount)
	}

	return file.NewList(files), nil
}

func (p *Processor) determineFileType(filename, content string) parser.FileType {
	// Check flags first
	if p.config.JSONFlag {
		return parser.FileTypeJSON
	}
	if p.config.YAMLFlag {
		return parser.FileTypeYAML
	}
	if p.config.CSVFlag {
		return parser.FileTypeCSV
	}
	if p.config.HTMLFlag {
		return parser.FileTypeHTML
	}
	if p.config.FileFlag {
		return parser.FileTypeFile
	}
	if p.config.TextFlag {
		return parser.FileTypeText
	}

	if filename == "" {
		return parser.FileTypeText
	}

	// Check if it's a directory
	if info, err := os.Stat(filename); err == nil && info.IsDir() {
		return parser.FileTypeFile
	}

	// Check for .env files
	if strings.HasPrefix(filepath.Base(filename), ".env") {
		return parser.FileTypeEnv
	}

	// Determine by extension
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".json":
		return parser.FileTypeJSON
	case ".yaml", ".yml":
		return parser.FileTypeYAML
	case ".csv":
		return parser.FileTypeCSV
	case ".xml":
		return parser.FileTypeXML
	case ".html", ".htm":
		return parser.FileTypeHTML
	default:
		return parser.FileTypeText
	}
}

func (p *Processor) fileTypeFromContentType(contentType string) parser.FileType {
	if contentType == "" {
		return parser.FileTypeText
	}

	parts := strings.Split(contentType, ";")
	if len(parts) == 0 {
		return parser.FileTypeText
	}

	mimeType := strings.TrimSpace(parts[0])
	switch {
	case strings.Contains(mimeType, "json"):
		return parser.FileTypeJSON
	case strings.Contains(mimeType, "yaml"):
		return parser.FileTypeYAML
	case strings.Contains(mimeType, "csv"):
		return parser.FileTypeCSV
	case strings.Contains(mimeType, "xml"):
		return parser.FileTypeXML
	case strings.Contains(mimeType, "html"):
		return parser.FileTypeHTML
	default:
		return parser.FileTypeText
	}
}

func (p *Processor) ExecuteQuery(data interface{}, query string) (interface{}, error) {
	// Build the command (convert pipe syntax to nested calls)
	command := p.buildCommand(query)

	// Execute the query using our evaluator
	return p.evaluator.Execute(command, data)
}

func (p *Processor) buildCommand(command string) string {
	if len(command) == 0 {
		return "$"
	}

	if command[0] == '.' || command[0] == '[' {
		command = "$" + command
	}

	// Handle pipe syntax
	parts := strings.Split(command, "|")
	out := ""

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if out == "" {
			out = part
			continue
		}

		if part[0] == '.' || part[0] == '[' {
			out += part
			continue
		}

		out = fmt.Sprintf("%s(%s)", part, out)
	}

	return out
}

func (p *Processor) PrintResult(result interface{}, format string) error {
	return p.printer.Print(result, format)
}

func (p *Processor) SaveToFile(result interface{}, filename string) error {
	// Determine file type from extension
	ext := strings.ToLower(filepath.Ext(filename))
	var fileType parser.FileType

	switch ext {
	case ".json":
		fileType = parser.FileTypeJSON
	case ".yaml", ".yml":
		fileType = parser.FileTypeYAML
	case ".csv":
		fileType = parser.FileTypeCSV
	case ".xml":
		fileType = parser.FileTypeXML
	default:
		fileType = parser.FileTypeJSON // Default to JSON
	}

	content, err := p.parser.Stringify(result, fileType)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, []byte(content), 0644)
}