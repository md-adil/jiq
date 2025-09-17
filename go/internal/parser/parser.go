package parser

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type FileType string

const (
	FileTypeJSON FileType = "json"
	FileTypeYAML FileType = "yaml"
	FileTypeCSV  FileType = "csv"
	FileTypeXML  FileType = "xml"
	FileTypeHTML FileType = "html"
	FileTypeFile FileType = "file"
	FileTypeText FileType = "text"
	FileTypeEnv  FileType = "env"
)

type Parser struct{}

func New() *Parser {
	return &Parser{}
}

func (p *Parser) Parse(content string, fileType FileType) (interface{}, error) {
	switch fileType {
	case FileTypeJSON:
		return p.parseJSON(content)
	case FileTypeYAML:
		return p.parseYAML(content)
	case FileTypeCSV:
		return p.parseCSV(content)
	case FileTypeXML:
		return p.parseXML(content)
	case FileTypeHTML:
		return p.parseHTML(content)
	case FileTypeEnv:
		return p.parseEnv(content)
	default:
		return content, nil
	}
}

func (p *Parser) Stringify(data interface{}, fileType FileType) (string, error) {
	switch fileType {
	case FileTypeJSON:
		return p.stringifyJSON(data)
	case FileTypeYAML:
		return p.stringifyYAML(data)
	case FileTypeCSV:
		return p.stringifyCSV(data)
	case FileTypeXML:
		return p.stringifyXML(data)
	default:
		return p.stringifyJSON(data)
	}
}

func (p *Parser) parseJSON(content string) (interface{}, error) {
	var result interface{}
	err := json.Unmarshal([]byte(content), &result)
	return result, err
}

func (p *Parser) stringifyJSON(data interface{}) (string, error) {
	bytes, err := json.MarshalIndent(data, "", "    ")
	return string(bytes), err
}

func (p *Parser) parseYAML(content string) (interface{}, error) {
	var result interface{}
	err := yaml.Unmarshal([]byte(content), &result)
	return result, err
}

func (p *Parser) stringifyYAML(data interface{}) (string, error) {
	bytes, err := yaml.Marshal(data)
	return string(bytes), err
}

func (p *Parser) parseCSV(content string) (interface{}, error) {
	reader := csv.NewReader(strings.NewReader(content))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return []map[string]interface{}{}, nil
	}

	// First row is header
	headers := records[0]
	var result []map[string]interface{}

	for i := 1; i < len(records); i++ {
		row := make(map[string]interface{})
		for j, value := range records[i] {
			if j < len(headers) {
				row[headers[j]] = value
			}
		}
		result = append(result, row)
	}

	return result, nil
}

func (p *Parser) stringifyCSV(data interface{}) (string, error) {
	// Convert data to slice of maps
	var records []map[string]interface{}

	switch v := data.(type) {
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				records = append(records, m)
			}
		}
	case []map[string]interface{}:
		records = v
	default:
		return "", fmt.Errorf("cannot convert to CSV: unsupported type")
	}

	if len(records) == 0 {
		return "", nil
	}

	// Get all unique keys for headers
	headerSet := make(map[string]bool)
	for _, record := range records {
		for key := range record {
			headerSet[key] = true
		}
	}

	var headers []string
	for key := range headerSet {
		headers = append(headers, key)
	}

	var output strings.Builder
	writer := csv.NewWriter(&output)

	// Write header
	writer.Write(headers)

	// Write records
	for _, record := range records {
		var row []string
		for _, header := range headers {
			if value, exists := record[header]; exists {
				row = append(row, fmt.Sprintf("%v", value))
			} else {
				row = append(row, "")
			}
		}
		writer.Write(row)
	}

	writer.Flush()
	return output.String(), nil
}

func (p *Parser) parseXML(content string) (interface{}, error) {
	var result interface{}
	err := xml.Unmarshal([]byte(content), &result)
	return result, err
}

func (p *Parser) stringifyXML(data interface{}) (string, error) {
	bytes, err := xml.MarshalIndent(data, "", "  ")
	return string(bytes), err
}

func (p *Parser) parseHTML(content string) (interface{}, error) {
	// For now, return as text. In a full implementation, we'd use goquery
	// to parse HTML and provide jQuery-like functionality
	return content, nil
}

func (p *Parser) parseEnv(content string) (interface{}, error) {
	result := make(map[string]string)
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Remove quotes if present
			if len(value) >= 2 {
				if (value[0] == '"' && value[len(value)-1] == '"') ||
					(value[0] == '\'' && value[len(value)-1] == '\'') {
					value = value[1 : len(value)-1]
				}
			}

			result[key] = value
		}
	}

	return result, nil
}