package filesystem

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// FileScanner é responsável por escanear diretórios e calcular hashes
type FileScanner struct{}

// NewFileScanner cria uma nova instância do FileScanner
func NewFileScanner() *FileScanner {
	return &FileScanner{}
}

// FindEmptyDirectories encontra diretórios vazios no sistema de arquivos
func (fs *FileScanner) FindEmptyDirectories(directory string, recursive bool) ([]string, error) {
	var emptyDirs []string

	err := fs.walkDirectoryForEmpty(directory, recursive, func(path string, info os.FileInfo) error {
		if !info.IsDir() {
			return nil
		}

		isEmpty, err := fs.isDirectoryEmpty(path)
		if err != nil {
			return err
		}

		if isEmpty {
			emptyDirs = append(emptyDirs, path)
		}

		return nil
	})

	return emptyDirs, err
}

// isDirectoryEmpty verifica se um diretório está vazio
func (fs *FileScanner) isDirectoryEmpty(dirPath string) (bool, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

// walkDirectoryForEmpty percorre o diretório aplicando a função para cada diretório
func (fs *FileScanner) walkDirectoryForEmpty(directory string, recursive bool, fn func(string, os.FileInfo) error) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.IsDir() {
			if recursive {
				if err := fs.walkDirectoryForEmpty(path, recursive, fn); err != nil {
					return err
				}
			}
			if err := fn(path, info); err != nil {
				return err
			}
		}
	}

	return nil
}

// RemoveEmptyDirectories remove diretórios vazios
func (fs *FileScanner) RemoveEmptyDirectories(directories []string, dryRun bool) error {
	for _, dir := range directories {
		if !dryRun {
			if err := os.Remove(dir); err != nil {
				return fmt.Errorf("erro ao remover diretório %s: %v", dir, err)
			}
		}
	}
	return nil
}

// ScanDirectory escaneia um diretório e retorna informações dos arquivos
func (fs *FileScanner) ScanDirectory(directory string, recursive bool) ([]*FileInfo, error) {
	var files []*FileInfo

	err := fs.walkDirectory(directory, recursive, func(path string, info os.FileInfo) error {
		if info.IsDir() {
			return nil
		}

		fileInfo := NewFileInfo(path, info)

		// Calcular hash do arquivo
		hash, err := fs.calculateFileHash(path)
		if err != nil {
			return fmt.Errorf("erro ao calcular hash de %s: %v", path, err)
		}
		fileInfo.Hash = hash

		files = append(files, fileInfo)
		return nil
	})

	return files, err
}

// walkDirectory percorre o diretório aplicando a função para cada arquivo
func (fs *FileScanner) walkDirectory(directory string, recursive bool, fn func(string, os.FileInfo) error) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue // Pula arquivos com erro
		}

		if info.IsDir() && recursive {
			if err := fs.walkDirectory(path, recursive, fn); err != nil {
				return err
			}
		} else {
			if err := fn(path, info); err != nil {
				return err
			}
		}
	}

	return nil
}

// CalculateFileHash calcula o hash SHA-256 de um arquivo (método público)
func (fs *FileScanner) CalculateFileHash(filePath string) (string, error) {
	return fs.calculateFileHash(filePath)
}

// calculateFileHash calcula o hash SHA-256 de um arquivo
func (fs *FileScanner) calculateFileHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
