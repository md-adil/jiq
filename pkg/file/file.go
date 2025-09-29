package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileType int

const (
	TypeUnknown FileType = iota
	TypeDirectory
	TypeExecutable
	TypeArchive
	TypeImage
	TypeVideo
	TypeAudio
	TypeDocument
	TypeCode
	TypeConfig
	TypeData
	TypeLink
)

type FileInfo struct {
	Name      string    `json:"name"`
	Filename  string    `json:"filename"`
	Ext       string    `json:"ext"`
	Size      int64     `json:"size"`
	Type      string    `json:"type"`
	FileType  FileType  `json:"fileType"`
	Date      time.Time `json:"date"`
	Modified  time.Time `json:"modified"`
	Accessed  time.Time `json:"accessed"`
	IsDir     bool      `json:"isDirectory"`
	IsFile    bool      `json:"isFile"`
	IsHidden  bool      `json:"isHidden"`
	IsSymlink bool      `json:"isSymlink"`
	Path      string    `json:"path"`
	Mode      string    `json:"mode"`
}

func NewInfo(path string, info os.FileInfo) FileInfo {
	ext := filepath.Ext(path)
	if len(ext) > 0 {
		ext = ext[1:] // Remove the dot
	}

	base := filepath.Base(path)
	isHidden := strings.HasPrefix(base, ".")
	isSymlink := info.Mode()&os.ModeSymlink != 0

	var fileType FileType
	var typeStr string

	if info.IsDir() {
		fileType = TypeDirectory
		typeStr = "directory"
	} else {
		fileType = getFileType(ext)
		typeStr = getTypeString(fileType)
	}

	// Check if file is executable
	if !info.IsDir() && info.Mode()&0111 != 0 {
		fileType = TypeExecutable
		typeStr = "executable"
	}

	return FileInfo{
		Name:      base,
		Filename:  info.Name(),
		Ext:       ext,
		Size:      info.Size(),
		Type:      typeStr,
		FileType:  fileType,
		Date:      info.ModTime(),
		Modified:  info.ModTime(),
		Accessed:  info.ModTime(), // Go doesn't provide access time easily
		IsDir:     info.IsDir(),
		IsFile:    !info.IsDir(),
		IsHidden:  isHidden,
		IsSymlink: isSymlink,
		Path:      path,
		Mode:      info.Mode().String(),
	}
}

func (f FileInfo) GetSize() string {
	if f.IsDir {
		return "--"
	}
	return formatFileSize(f.Size)
}

func (f FileInfo) GetType() string {
	if f.IsDir {
		return "directory"
	}
	return f.Type
}

func (f FileInfo) GetIcon() string {
	switch f.FileType {
	case TypeDirectory:
		return "📁"
	case TypeExecutable:
		return "⚡"
	case TypeArchive:
		return "📦"
	case TypeImage:
		return "🖼️"
	case TypeVideo:
		return "🎥"
	case TypeAudio:
		return "🎵"
	case TypeDocument:
		return "📄"
	case TypeCode:
		return "💻"
	case TypeConfig:
		return "⚙️"
	case TypeData:
		return "💾"
	case TypeLink:
		return "🔗"
	default:
		return "📄"
	}
}

func (f FileInfo) GetColorCode() string {
	if f.IsSymlink {
		return "\033[36m" // Cyan for symlinks
	}

	switch f.FileType {
	case TypeDirectory:
		return "\033[34m" // Blue
	case TypeExecutable:
		return "\033[32m" // Green
	case TypeArchive:
		return "\033[31m" // Red
	case TypeImage:
		return "\033[35m" // Magenta
	case TypeVideo:
		return "\033[35m" // Magenta
	case TypeAudio:
		return "\033[35m" // Magenta
	case TypeDocument:
		return "\033[33m" // Yellow
	case TypeCode:
		return "\033[32m" // Green
	case TypeConfig:
		return "\033[33m" // Yellow
	case TypeData:
		return "\033[37m" // White
	default:
		return "\033[0m" // Reset/default
	}
}

func (f FileInfo) GetColoredName() string {
	colorCode := f.GetColorCode()
	resetCode := "\033[0m"

	name := f.Name
	if f.IsHidden {
		name = "\033[2m" + name + resetCode // Dim for hidden files
	}

	return colorCode + name + resetCode
}

// File operations
func (f FileInfo) Rename(newName string) error {
	dir := filepath.Dir(f.Path)
	newPath := filepath.Join(dir, newName)
	return os.Rename(f.Path, newPath)
}

func (f FileInfo) Move(newPath string) error {
	return os.Rename(f.Path, newPath)
}

func (f FileInfo) Delete() error {
	if f.IsDir {
		return os.RemoveAll(f.Path)
	}
	return os.Remove(f.Path)
}

func (f FileInfo) Copy(dest string) error {
	if f.IsDir {
		return copyDir(f.Path, dest)
	}
	return copyFile(f.Path, dest)
}

func (f FileInfo) Read() (string, error) {
	if f.IsDir {
		return "", fmt.Errorf("cannot read directory")
	}

	content, err := os.ReadFile(f.Path)
	return string(content), err
}

func (f FileInfo) Write(content string) error {
	if f.IsDir {
		return fmt.Errorf("cannot write to directory")
	}

	return os.WriteFile(f.Path, []byte(content), 0644)
}

type List struct {
	Files    []FileInfo `json:"files"`
	Streamed bool       `json:"streamed"`
	Total    int        `json:"total"`
}

func NewList(files []FileInfo) *List {
	return &List{
		Files:    files,
		Streamed: false,
		Total:    len(files),
	}
}

func NewStreamedList(files []FileInfo, total int) *List {
	return &List{
		Files:    files,
		Streamed: true,
		Total:    total,
	}
}

// Array-like methods for List
func (fl *List) Filter(predicate func(FileInfo) bool) *List {
	var filtered []FileInfo
	for _, file := range fl.Files {
		if predicate(file) {
			filtered = append(filtered, file)
		}
	}
	return NewList(filtered)
}

func (fl *List) Map(mapper func(FileInfo) interface{}) []interface{} {
	result := make([]interface{}, len(fl.Files))
	for i, file := range fl.Files {
		result[i] = mapper(file)
	}
	return result
}

func (fl *List) Each(fn func(FileInfo)) {
	for _, file := range fl.Files {
		fn(file)
	}
}

func (fl *List) Length() int {
	return len(fl.Files)
}

func (fl *List) First() *FileInfo {
	if len(fl.Files) == 0 {
		return nil
	}
	return &fl.Files[0]
}

func (fl *List) Last() *FileInfo {
	if len(fl.Files) == 0 {
		return nil
	}
	return &fl.Files[len(fl.Files)-1]
}

func (fl *List) Head(n int) *List {
	if n <= 0 {
		return NewList([]FileInfo{})
	}
	if n >= len(fl.Files) {
		return fl
	}
	return NewList(fl.Files[:n])
}

func (fl *List) Tail(n int) *List {
	if n <= 0 {
		return fl
	}
	if n >= len(fl.Files) {
		return NewList([]FileInfo{})
	}
	start := len(fl.Files) - n
	return NewList(fl.Files[start:])
}

// Utility functions
func formatFileSize(bytes int64) string {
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

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = destFile.ReadFrom(sourceFile)
	return err
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		destPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		return copyFile(path, destPath)
	})
}

// Helper functions for file type detection
func getFileType(ext string) FileType {
	ext = strings.ToLower(ext)

	// Code files
	codeExts := []string{"go", "js", "ts", "py", "java", "c", "cpp", "h", "hpp", "rs", "php", "rb", "swift", "kt", "scala", "clj", "hs", "ml", "elm", "dart", "lua", "pl", "sh", "bash", "zsh", "fish", "ps1", "cmd", "bat"}
	for _, e := range codeExts {
		if ext == e {
			return TypeCode
		}
	}

	// Archives
	archiveExts := []string{"zip", "tar", "gz", "bz2", "xz", "7z", "rar", "deb", "rpm", "dmg", "pkg", "msi", "exe"}
	for _, e := range archiveExts {
		if ext == e {
			return TypeArchive
		}
	}

	// Images
	imageExts := []string{"jpg", "jpeg", "png", "gif", "bmp", "tiff", "tif", "svg", "webp", "ico", "psd", "ai", "eps"}
	for _, e := range imageExts {
		if ext == e {
			return TypeImage
		}
	}

	// Videos
	videoExts := []string{"mp4", "avi", "mov", "wmv", "flv", "webm", "mkv", "m4v", "3gp", "ogv"}
	for _, e := range videoExts {
		if ext == e {
			return TypeVideo
		}
	}

	// Audio
	audioExts := []string{"mp3", "wav", "flac", "aac", "ogg", "wma", "m4a", "opus"}
	for _, e := range audioExts {
		if ext == e {
			return TypeAudio
		}
	}

	// Documents
	docExts := []string{"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "odt", "ods", "odp", "rtf", "txt", "md", "tex"}
	for _, e := range docExts {
		if ext == e {
			return TypeDocument
		}
	}

	// Config files
	configExts := []string{"json", "yaml", "yml", "toml", "ini", "conf", "config", "cfg", "xml", "plist", "env"}
	for _, e := range configExts {
		if ext == e {
			return TypeConfig
		}
	}

	// Data files
	dataExts := []string{"csv", "tsv", "db", "sqlite", "sql", "log"}
	for _, e := range dataExts {
		if ext == e {
			return TypeData
		}
	}

	return TypeUnknown
}

func getTypeString(fileType FileType) string {
	switch fileType {
	case TypeDirectory:
		return "directory"
	case TypeExecutable:
		return "executable"
	case TypeArchive:
		return "archive"
	case TypeImage:
		return "image"
	case TypeVideo:
		return "video"
	case TypeAudio:
		return "audio"
	case TypeDocument:
		return "document"
	case TypeCode:
		return "code"
	case TypeConfig:
		return "config"
	case TypeData:
		return "data"
	case TypeLink:
		return "link"
	default:
		return "file"
	}
}
