package operations

import (
	"fmt"
	"os"
	"path/filepath"

	"devops-go-duplicate-detector/internal/filesystem"
	"devops-go-duplicate-detector/internal/types"
)

// RemoveEmptyFolders remove pastas vazias
func RemoveEmptyFolders(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	emptyDirs, err := fileScanner.FindEmptyDirectories(cfg.Directory, cfg.Recursive)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar diretórios vazios: %v", err)
	}

	if len(emptyDirs) == 0 {
		return &types.OperationResult{
			Success: true,
			Message: "Nenhum diretório vazio encontrado.",
		}, nil
	}

	result := &types.OperationResult{
		Success:        true,
		FilesProcessed: len(emptyDirs),
	}

	fmt.Printf("\nDiretórios vazios encontrados:\n")
	for _, dir := range emptyDirs {
		if cfg.DryRun {
			fmt.Printf("  SERIA REMOVIDO -> %s\n", dir)
		} else {
			fmt.Printf("  REMOVIDO -> %s\n", dir)
		}
	}

	if err := fileScanner.RemoveEmptyDirectories(emptyDirs, cfg.DryRun); err != nil {
		return nil, fmt.Errorf("erro ao remover diretórios vazios: %v", err)
	}

	fmt.Printf("\nResumo diretórios vazios:\n")
	if cfg.DryRun {
		fmt.Printf("- Diretórios que seriam removidos: %d\n", len(emptyDirs))
	} else {
		fmt.Printf("- Diretórios removidos: %d\n", len(emptyDirs))
	}

	return result, nil
}

// UnionFolders mescla pastas duplicadas
func UnionFolders(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	baseDir := cfg.Directory
	if baseDir == "" {
		var err error
		baseDir, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("erro ao obter diretório atual: %v", err)
		}
	}

	originalFolder := cfg.UnionFolders[0]
	duplicateFolders := cfg.UnionFolders[1:]

	originalPath := filepath.Join(baseDir, originalFolder)

	if _, err := os.Stat(originalPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("pasta original não encontrada: %s", originalPath)
	}

	if cfg.Verbose {
		fmt.Printf("Pasta original: %s\n", originalPath)
		fmt.Printf("Pastas duplicadas: %v\n", duplicateFolders)
		fmt.Println()
	}

	result := &types.OperationResult{
		Success: true,
	}
	var movedFiles []string

	for _, duplicateFolder := range duplicateFolders {
		duplicatePath := filepath.Join(baseDir, duplicateFolder)

		if _, err := os.Stat(duplicatePath); os.IsNotExist(err) {
			fmt.Printf("AVISO: Pasta duplicada não encontrada: %s\n", duplicatePath)
			continue
		}

		if cfg.Verbose {
			fmt.Printf("Processando pasta: %s\n", duplicatePath)
		}

		files, err := fileScanner.ScanDirectory(duplicatePath, true)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear pasta %s: %v", duplicatePath, err)
		}

		moved, size, err := moveUniqueFiles(originalPath, duplicatePath, files, cfg.DryRun, cfg.Verbose)
		if err != nil {
			return nil, fmt.Errorf("erro ao mover arquivos de %s: %v", duplicatePath, err)
		}

		result.FilesProcessed += moved
		result.TotalSize += size
		if moved > 0 {
			movedFiles = append(movedFiles, fmt.Sprintf("De %s: %d arquivos movidos", duplicateFolder, moved))
		}

		// Remover pasta duplicada após mesclagem
		if !cfg.DryRun {
			if err := removeFolderRecursively(duplicatePath, cfg.Verbose); err != nil {
				fmt.Printf("AVISO: Erro ao remover pasta %s: %v\n", duplicatePath, err)
			} else if cfg.Verbose {
				fmt.Printf("  PASTA REMOVIDA: %s\n", duplicatePath)
			}
		} else if cfg.Verbose {
			fmt.Printf("  SERIA REMOVIDA: %s\n", duplicatePath)
		}
	}

	// Exibir resumo
	fmt.Printf("\nResumo da mesclagem:\n")
	if cfg.DryRun {
		fmt.Printf("- Arquivos que seriam movidos: %d\n", result.FilesProcessed)
		fmt.Printf("- Espaço que seria liberado/reorganizado: %s\n", formatBytes(result.TotalSize))
		fmt.Printf("- Pastas duplicadas que seriam removidas: %d\n", len(duplicateFolders))
		fmt.Println("- Execute sem --dry-run para realizar a mesclagem")
	} else {
		fmt.Printf("- Arquivos movidos: %d\n", result.FilesProcessed)
		fmt.Printf("- Espaço liberado/reorganizado: %s\n", formatBytes(result.TotalSize))
		fmt.Printf("- Pastas duplicadas removidas: %d\n", len(duplicateFolders))
	}

	if len(movedFiles) > 0 {
		for _, info := range movedFiles {
			fmt.Printf("- %s\n", info)
		}
	} else if result.FilesProcessed == 0 && result.TotalSize > 0 {
		fmt.Printf("- Apenas duplicados foram removidos (sem movimentação necessária)\n")
	}

	return result, nil
}

// moveUniqueFiles move arquivos únicos de origem para destino
func moveUniqueFiles(originalPath, duplicatePath string, files []*filesystem.FileInfo, dryRun, verbose bool) (int, int64, error) {
	moved := 0
	totalSize := int64(0)

	for _, file := range files {
		relPath, err := filepath.Rel(duplicatePath, file.Path)
		if err != nil {
			continue
		}

		destPath := filepath.Join(originalPath, relPath)

		if _, err := os.Stat(destPath); err == nil {
			fileScanner := filesystem.NewFileScanner()
			destHash, err := fileScanner.CalculateFileHash(destPath)
			if err != nil {
				if verbose {
					fmt.Printf("  ERRO ao calcular hash de %s: %v\n", destPath, err)
				}
				continue
			}

			if file.Hash == destHash {
				if dryRun {
					fmt.Printf("  SERIA REMOVIDO (duplicado): %s\n", file.Path)
				} else {
					if err := os.Remove(file.Path); err != nil {
						if verbose {
							fmt.Printf("  ERRO ao remover %s: %v\n", file.Path, err)
						}
					} else {
						fmt.Printf("  REMOVIDO (duplicado): %s\n", file.Path)
						totalSize += file.Size
					}
				}
			} else {
				destPath = generateUniqueName(destPath)
				if err := moveFile(file.Path, destPath, dryRun, verbose); err != nil {
					if verbose {
						fmt.Printf("  ERRO ao mover %s: %v\n", file.Path, err)
					}
				} else {
					moved++
					totalSize += file.Size
				}
			}
		} else {
			if err := moveFile(file.Path, destPath, dryRun, verbose); err != nil {
				if verbose {
					fmt.Printf("  ERRO ao mover %s: %v\n", file.Path, err)
				}
			} else {
				moved++
				totalSize += file.Size
			}
		}
	}

	return moved, totalSize, nil
}

// moveFile move um arquivo de origem para destino
func moveFile(srcPath, destPath string, dryRun, verbose bool) error {
	destDir := filepath.Dir(destPath)
	if !dryRun {
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return err
		}
	}

	if dryRun {
		fmt.Printf("  SERIA MOVIDO: %s -> %s\n", srcPath, destPath)
	} else {
		if err := os.Rename(srcPath, destPath); err != nil {
			return err
		}
		if verbose {
			fmt.Printf("  MOVIDO: %s -> %s\n", srcPath, destPath)
		}
	}

	return nil
}

// removeFolderRecursively remove uma pasta e o seu conteúdo recursivamente
func removeFolderRecursively(path string, verbose bool) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}

	if verbose {
		err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if filePath != path {
				if info.IsDir() {
					fmt.Printf("  REMOVENDO diretório: %s\n", filePath)
				} else {
					fmt.Printf("  REMOVENDO arquivo: %s\n", filePath)
				}
			}
			return nil
		})
		if err != nil {
			fmt.Printf("  AVISO: Erro ao listar conteúdo de %s: %v\n", path, err)
		}
	}

	return os.RemoveAll(path)
}
