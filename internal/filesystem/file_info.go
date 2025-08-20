package filesystem

import (
	"os"
	"time"
)

// FileInfo representa informações sobre um arquivo
type FileInfo struct {
	Path    string
	Name    string
	Size    int64
	ModTime time.Time
	Hash    string
}

// NewFileInfo cria uma nova instância de FileInfo
func NewFileInfo(path string, info os.FileInfo) *FileInfo {
	return &FileInfo{
		Path:    path,
		Name:    info.Name(),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}
}
