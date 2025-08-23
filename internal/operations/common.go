package operations

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"devops-go-duplicate-detector/internal/types"
)

// formatBytes converte bytes para formato legível
func formatBytes(bytes int64) string {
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

// generateUniqueName gera um nome único para evitar conflitos
func generateUniqueName(path string) string {
	dir := filepath.Dir(path)
	name := filepath.Base(path)
	ext := filepath.Ext(name)
	nameWithoutExt := strings.TrimSuffix(name, ext)

	counter := 1
	for {
		newName := fmt.Sprintf("%s (%d)%s", nameWithoutExt, counter, ext)
		newPath := filepath.Join(dir, newName)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
		counter++
	}
}

// saveOutputFile salva a lista de arquivos deletados em um arquivo
func saveOutputFile(filename string, deletedFiles []types.DeletedFileInfo, dryRun bool) error {
	// Criar diretório se não existir
	dir := filepath.Dir(filename)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("erro ao criar diretório %s: %v", dir, err)
		}
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo %s: %v", filename, err)
	}
	defer file.Close()

	// Cabeçalho
	status := "DELETADOS"
	if dryRun {
		status = "SERIAM DELETADOS (DRY-RUN)"
	}

	fmt.Fprintf(file, "# Relatório de Arquivos Duplicados %s\n", status)
	fmt.Fprintf(file, "# Gerado em: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(file, "# Total de arquivos: %d\n", len(deletedFiles))
	fmt.Fprintf(file, "#\n")
	fmt.Fprintf(file, "# Formato: [TIMESTAMP] [TAMANHO] [MOTIVO] [HASH] [CAMINHO]\n")
	fmt.Fprintf(file, "#\n\n")

	totalSize := int64(0)
	for _, deleted := range deletedFiles {
		fmt.Fprintf(file, "[%s] [%s] [%s] [%s] %s\n",
			deleted.Timestamp.Format("2006-01-02 15:04:05"),
			formatBytes(deleted.Size),
			deleted.Reason,
			deleted.Hash[:16]+"...",
			deleted.Path,
		)
		totalSize += deleted.Size
	}

	fmt.Fprintf(file, "\n# Resumo:\n")
	fmt.Fprintf(file, "# Total de arquivos %s: %d\n", strings.ToLower(status), len(deletedFiles))
	fmt.Fprintf(file, "# Espaço total %s: %s\n",
		func() string {
			if dryRun {
				return "que seria liberado"
			}
			return "liberado"
		}(), formatBytes(totalSize))

	return nil
}

// printOperationSummary imprime o resumo de uma operação
func printOperationSummary(operationType string, result *types.OperationResult, config *types.Config) {
	fmt.Printf("\nResumo da %s:\n", operationType)

	if config.DryRun {
		if operationType == "renomeação" {
			fmt.Printf("- Arquivos que seriam renomeados: %d\n", result.FilesProcessed)
			fmt.Printf("- Espaço total dos arquivos: %s\n", formatBytes(result.TotalSize))
		} else {
			fmt.Printf("- Arquivos que seriam removidos: %d\n", result.FilesProcessed)
			fmt.Printf("- Espaço que seria liberado: %s\n", formatBytes(result.TotalSize))
		}
		fmt.Println("- Execute sem --dry-run para realizar a operação")
	} else {
		if operationType == "renomeação" {
			fmt.Printf("- Arquivos renomeados: %d\n", result.FilesProcessed)
			fmt.Printf("- Espaço total dos arquivos: %s\n", formatBytes(result.TotalSize))
		} else {
			fmt.Printf("- Arquivos removidos: %d\n", result.FilesProcessed)
			fmt.Printf("- Espaço liberado: %s\n", formatBytes(result.TotalSize))
		}
	}

	// Salvar arquivo de output se especificado
	if config.OutputFile != "" && len(result.DeletedFiles) > 0 {
		if err := saveOutputFile(config.OutputFile, result.DeletedFiles, config.DryRun); err != nil {
			fmt.Printf("Erro ao salvar arquivo de output: %v\n", err)
		} else {
			fmt.Printf("- Lista salva em: %s\n", config.OutputFile)
		}
	}
}
