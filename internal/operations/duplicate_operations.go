package operations

import (
	"fmt"
	"os"
	"time"

	"devops-go-duplicate-detector/internal/detector"
	"devops-go-duplicate-detector/internal/filesystem"
	"devops-go-duplicate-detector/internal/types"
)

// DeleteDuplicates detecta e remove arquivos duplicados
func DeleteDuplicates(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	duplicateDetector := detector.NewDuplicateDetector()

	files, err := fileScanner.ScanDirectory(cfg.Directory, cfg.Recursive)
	if err != nil {
		return nil, fmt.Errorf("erro ao escanear diretório: %v", err)
	}

	if cfg.Verbose {
		fmt.Printf("Encontrados %d arquivos para análise\n", len(files))
	}

	duplicates := duplicateDetector.FindDuplicates(files)

	if len(duplicates) == 0 {
		return &types.OperationResult{
			Success: true,
			Message: "Nenhum arquivo duplicado encontrado.",
		}, nil
	}

	result := &types.OperationResult{
		Success: true,
	}

	for hash, fileGroup := range duplicates {
		if cfg.Verbose {
			fmt.Printf("\nGrupo de duplicados (hash: %s):\n", hash[:16]+"...")
		}

		toDelete := duplicateDetector.SelectFilesToDelete(fileGroup)

		for _, file := range toDelete {
			reason := getDeletionReason(file, fileGroup)

			fmt.Printf("  %s -> %s (tamanho: %s)\n",
				reason, file.Path, formatBytes(file.Size))

			result.DeletedFiles = append(result.DeletedFiles, types.DeletedFileInfo{
				Path:      file.Path,
				Size:      file.Size,
				Reason:    reason,
				Hash:      hash,
				Timestamp: time.Now(),
			})

			if !cfg.DryRun {
				if err := os.Remove(file.Path); err != nil {
					fmt.Printf("ERRO ao remover %s: %v\n", file.Path, err)
					continue
				}
			}

			result.FilesProcessed++
			result.TotalSize += file.Size
		}
	}

	printOperationSummary("detecção de duplicados", result, cfg)
	return result, nil
}

// getDeletionReason determina o motivo da exclusão
func getDeletionReason(file *filesystem.FileInfo, group []*filesystem.FileInfo) string {
	for _, other := range group {
		if file != other && detector.IsNameBasedDuplicate(file.Name, other.Name) {
			return "REMOVIDO (cópia por nome)"
		}
	}
	return "REMOVIDO (mais antigo)"
}
