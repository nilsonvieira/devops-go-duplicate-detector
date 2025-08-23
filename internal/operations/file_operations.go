package operations

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"devops-go-duplicate-detector/internal/config"
	"devops-go-duplicate-detector/internal/filesystem"
	"devops-go-duplicate-detector/internal/types"
)

// RemoveByType remove todos os arquivos com a extensão especificada
func RemoveByType(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	if cfg.Verbose {
		fmt.Printf("Buscando arquivos com extensão: %s\n", cfg.FileType)
		fmt.Printf("Diretório: %s\n", cfg.Directory)
		fmt.Printf("Recursivo: %t\n", cfg.Recursive)
		fmt.Println()
	}

	files, err := fileScanner.ScanDirectory(cfg.Directory, cfg.Recursive)
	if err != nil {
		return nil, fmt.Errorf("erro ao escanear diretório: %v", err)
	}

	ext := config.NormalizeFileExtension(cfg.FileType)
	var matchingFiles []*filesystem.FileInfo

	for _, file := range files {
		if strings.ToLower(filepath.Ext(file.Path)) == ext {
			matchingFiles = append(matchingFiles, file)
		}
	}

	if len(matchingFiles) == 0 {
		return &types.OperationResult{
			Success: true,
			Message: fmt.Sprintf("Nenhum arquivo encontrado com extensão %s", cfg.FileType),
		}, nil
	}

	if cfg.Verbose {
		fmt.Printf("Encontrados %d arquivos com extensão %s\n", len(matchingFiles), cfg.FileType)
	}

	result := &types.OperationResult{
		Success: true,
	}

	for _, file := range matchingFiles {
		if cfg.DryRun {
			fmt.Printf("  SERIA REMOVIDO: %s (tamanho: %s)\n", file.Path, formatBytes(file.Size))
		} else {
			if err := os.Remove(file.Path); err != nil {
				fmt.Printf("ERRO ao remover %s: %v\n", file.Path, err)
				continue
			}
			fmt.Printf("  REMOVIDO: %s (tamanho: %s)\n", file.Path, formatBytes(file.Size))
		}

		result.DeletedFiles = append(result.DeletedFiles, types.DeletedFileInfo{
			Path:      file.Path,
			Size:      file.Size,
			Reason:    "REMOVIDO (por tipo)",
			Hash:      file.Hash,
			Timestamp: time.Now(),
		})

		result.FilesProcessed++
		result.TotalSize += file.Size
	}

	printOperationSummary("remoção por tipo", result, cfg)
	return result, nil
}

// RemoveByFileName remove arquivo específico pelo nome
func RemoveByFileName(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	if cfg.Verbose {
		fmt.Printf("Buscando arquivo: %s\n", cfg.FileName)
		fmt.Printf("Diretório: %s\n", cfg.Directory)
		fmt.Printf("Recursivo: %t\n", cfg.Recursive)
		fmt.Println()
	}

	files, err := fileScanner.ScanDirectory(cfg.Directory, cfg.Recursive)
	if err != nil {
		return nil, fmt.Errorf("erro ao escanear diretório: %v", err)
	}

	var matchingFiles []*filesystem.FileInfo
	for _, file := range files {
		if strings.EqualFold(filepath.Base(file.Path), cfg.FileName) {
			matchingFiles = append(matchingFiles, file)
		}
	}

	if len(matchingFiles) == 0 {
		return &types.OperationResult{
			Success: true,
			Message: fmt.Sprintf("Arquivo não encontrado: %s", cfg.FileName),
		}, nil
	}

	if cfg.Verbose {
		fmt.Printf("Encontradas %d ocorrências do arquivo %s\n", len(matchingFiles), cfg.FileName)
	}

	result := &types.OperationResult{
		Success: true,
	}

	for _, file := range matchingFiles {
		if cfg.DryRun {
			fmt.Printf("  SERIA REMOVIDO: %s (tamanho: %s)\n", file.Path, formatBytes(file.Size))
		} else {
			if err := os.Remove(file.Path); err != nil {
				fmt.Printf("ERRO ao remover %s: %v\n", file.Path, err)
				continue
			}
			fmt.Printf("  REMOVIDO: %s (tamanho: %s)\n", file.Path, formatBytes(file.Size))
		}

		result.DeletedFiles = append(result.DeletedFiles, types.DeletedFileInfo{
			Path:      file.Path,
			Size:      file.Size,
			Reason:    "REMOVIDO (por nome)",
			Hash:      file.Hash,
			Timestamp: time.Now(),
		})

		result.FilesProcessed++
		result.TotalSize += file.Size
	}

	printOperationSummary("remoção por nome", result, cfg)
	return result, nil
}

// RenameFiles renomeia arquivos de cópia para nome normal
func RenameFiles(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	if cfg.Verbose {
		fmt.Printf("Buscando arquivos com nomes de cópia para renomear\n")
		fmt.Printf("Diretório: %s\n", cfg.Directory)
		fmt.Printf("Recursivo: %t\n", cfg.Recursive)
		fmt.Println()
	}

	files, err := fileScanner.ScanDirectory(cfg.Directory, cfg.Recursive)
	if err != nil {
		return nil, fmt.Errorf("erro ao escanear diretório: %v", err)
	}

	copyPatterns := []*regexp.Regexp{
		regexp.MustCompile(`^(.+?)\s+\(\d+\)(\.[^.]+)?$`),       // arquivo (2).txt
		regexp.MustCompile(`^(.+?)\s+\d+(\.[^.]+)?$`),           // arquivo 2.txt
		regexp.MustCompile(`^(.+?)\s+-\s+[Cc]opy(\.[^.]+)?$`),   // arquivo - Copy.txt
		regexp.MustCompile(`^(.+?)\s+-\s+[Cc]opia(\.[^.]+)?$`),  // arquivo - Copia.txt
		regexp.MustCompile(`^[Cc]opy\s+of\s+(.+?)(\.[^.]+)?$`),  // Copy of arquivo.txt
		regexp.MustCompile(`^[Cc]opia\s+de\s+(.+?)(\.[^.]+)?$`), // Copia de arquivo.txt
	}

	var matchingFiles []*filesystem.FileInfo
	var newNames []string

	for _, file := range files {
		fileName := filepath.Base(file.Path)
		originalName := ""

		for _, pattern := range copyPatterns {
			if matches := pattern.FindStringSubmatch(fileName); len(matches) > 0 {
				if len(matches) >= 2 {
					ext := ""
					if len(matches) >= 3 && matches[2] != "" {
						ext = matches[2]
					}
					originalName = matches[1] + ext
					break
				}
			}
		}

		if originalName != "" {
			newPath := filepath.Join(filepath.Dir(file.Path), originalName)

			if _, err := os.Stat(newPath); err == nil {
				newPath = generateUniqueName(newPath)
			}

			matchingFiles = append(matchingFiles, file)
			newNames = append(newNames, newPath)
		}
	}

	if len(matchingFiles) == 0 {
		return &types.OperationResult{
			Success: true,
			Message: "Nenhum arquivo com nome de cópia encontrado para renomear",
		}, nil
	}

	if cfg.Verbose {
		fmt.Printf("Encontrados %d arquivos com nomes de cópia\n", len(matchingFiles))
	}

	result := &types.OperationResult{
		Success: true,
	}

	for i, file := range matchingFiles {
		newPath := newNames[i]
		oldName := filepath.Base(file.Path)
		newName := filepath.Base(newPath)

		if cfg.DryRun {
			fmt.Printf("  SERIA RENOMEADO: %s -> %s (tamanho: %s)\n", oldName, newName, formatBytes(file.Size))
		} else {
			if err := os.Rename(file.Path, newPath); err != nil {
				fmt.Printf("ERRO ao renomear %s: %v\n", file.Path, err)
				continue
			}
			fmt.Printf("  RENOMEADO: %s -> %s (tamanho: %s)\n", oldName, newName, formatBytes(file.Size))
		}

		result.FilesProcessed++
		result.TotalSize += file.Size
	}

	printOperationSummary("renomeação", result, cfg)
	return result, nil
}
