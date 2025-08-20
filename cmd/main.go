package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"devops-go-duplicate-detector/internal/detector"
	"devops-go-duplicate-detector/internal/filesystem"
)

type Config struct {
	Directory  string
	Recursive  bool
	DryRun     bool
	Verbose    bool
	OutputFile string
	NilFolders bool
}

// DeletedFileInfo armazena informações sobre arquivos deletados
type DeletedFileInfo struct {
	Path      string
	Size      int64
	Reason    string
	Hash      string
	Timestamp time.Time
}

func main() {
	config := parseFlags()

	if err := validateConfig(config); err != nil {
		log.Fatal(err)
	}

	if config.Verbose {
		fmt.Printf("Iniciando detecção de duplicados em: %s\n", config.Directory)
		fmt.Printf("Modo recursivo: %t\n", config.Recursive)
		fmt.Printf("Modo dry-run: %t\n", config.DryRun)
		fmt.Printf("Buscar pastas vazias: %t\n", config.NilFolders)
		fmt.Println()
	}

	// Criar instâncias dos serviços
	fileScanner := filesystem.NewFileScanner()
	
	// Processar pastas vazias se solicitado
	if config.NilFolders {
		emptyDirs, err := fileScanner.FindEmptyDirectories(config.Directory, config.Recursive)
		if err != nil {
			log.Fatalf("Erro ao buscar diretórios vazios: %v", err)
		}

		if len(emptyDirs) > 0 {
			fmt.Printf("\nDiretórios vazios encontrados:\n")
			for _, dir := range emptyDirs {
				if config.DryRun {
					fmt.Printf("  SERIA REMOVIDO -> %s\n", dir)
				} else {
					fmt.Printf("  REMOVIDO -> %s\n", dir)
				}
			}

			if err := fileScanner.RemoveEmptyDirectories(emptyDirs, config.DryRun); err != nil {
				fmt.Printf("Erro ao remover diretórios vazios: %v\n", err)
			}

			fmt.Printf("\nResumo diretórios vazios:\n")
			if config.DryRun {
				fmt.Printf("- Diretórios que seriam removidos: %d\n", len(emptyDirs))
			} else {
				fmt.Printf("- Diretórios removidos: %d\n", len(emptyDirs))
			}
		} else {
			fmt.Println("Nenhum diretório vazio encontrado.")
		}
		return
	}

	// Escanear arquivos para detecção de duplicados
	duplicateDetector := detector.NewDuplicateDetector()
	
	files, err := fileScanner.ScanDirectory(config.Directory, config.Recursive)
	if err != nil {
		log.Fatalf("Erro ao escanear diretório: %v", err)
	}

	if config.Verbose {
		fmt.Printf("Encontrados %d arquivos para análise\n", len(files))
	}

	// Detectar duplicados
	duplicates := duplicateDetector.FindDuplicates(files)

	if len(duplicates) == 0 {
		fmt.Println("Nenhum arquivo duplicado encontrado.")
		return
	}

	// Processar duplicados
	totalRemoved := 0
	totalSize := int64(0)
	var deletedFiles []DeletedFileInfo

	for hash, fileGroup := range duplicates {
		if config.Verbose {
			fmt.Printf("\nGrupo de duplicados (hash: %s):\n", hash[:16]+"...")
		}

		toDelete := duplicateDetector.SelectFilesToDelete(fileGroup)

		for _, file := range toDelete {
			reason := getDeletionReason(file, fileGroup)

			// Sempre lista os arquivos que serão/foram deletados
			fmt.Printf("  %s -> %s (tamanho: %s)\n",
				reason, file.Path, formatBytes(file.Size))

			// Registra para o arquivo de output
			deletedFiles = append(deletedFiles, DeletedFileInfo{
				Path:      file.Path,
				Size:      file.Size,
				Reason:    reason,
				Hash:      hash,
				Timestamp: time.Now(),
			})

			if !config.DryRun {
				if err := os.Remove(file.Path); err != nil {
					fmt.Printf("ERRO ao remover %s: %v\n", file.Path, err)
					continue
				}
			}

			totalRemoved++
			totalSize += file.Size
		}
	}

	// Salvar arquivo de output se especificado
	if config.OutputFile != "" {
		if err := saveOutputFile(config.OutputFile, deletedFiles, config.DryRun); err != nil {
			fmt.Printf("Erro ao salvar arquivo de output: %v\n", err)
		} else {
			fmt.Printf("- Lista salva em: %s\n", config.OutputFile)
		}
	}

	// Exibir resumo
	fmt.Printf("\nResumo:\n")
	if config.DryRun {
		fmt.Printf("- Arquivos que seriam removidos: %d\n", totalRemoved)
		fmt.Printf("- Espaço que seria liberado: %s\n", formatBytes(totalSize))
		fmt.Println("- Execute sem --dry-run para remover os arquivos")
	} else {
		fmt.Printf("- Arquivos removidos: %d\n", totalRemoved)
		fmt.Printf("- Espaço liberado: %s\n", formatBytes(totalSize))
	}
}

func parseFlags() *Config {
	config := &Config{}

	flag.StringVar(&config.Directory, "directory", "", "Diretório para busca de duplicados (obrigatório)")
	flag.BoolVar(&config.Recursive, "recursive", false, "Busca recursiva em subdiretórios")
	flag.BoolVar(&config.DryRun, "dry-run", false, "Apenas simula a remoção sem deletar arquivos")
	flag.BoolVar(&config.Verbose, "verbose", false, "Exibe informações detalhadas")
	flag.StringVar(&config.OutputFile, "output", "", "Arquivo para salvar lista de arquivos deletados")
	flag.BoolVar(&config.NilFolders, "nil-folders", false, "Busca e remove pastas vazias")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: %s [opções]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Detecta e remove arquivos duplicados baseado no conteúdo e padrões de nome.\n\n")
		fmt.Fprintf(os.Stderr, "Opções:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExemplos:\n")
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --recursive\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --dry-run --verbose\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --output deleted_files.txt\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --nil-folders\n", os.Args[0])
	}

	flag.Parse()
	return config
}

func validateConfig(config *Config) error {
	if config.Directory == "" {
		return fmt.Errorf("o parâmetro --directory é obrigatório")
	}

	info, err := os.Stat(config.Directory)
	if err != nil {
		return fmt.Errorf("erro ao acessar diretório %s: %v", config.Directory, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%s não é um diretório", config.Directory)
	}

	return nil
}

func getDeletionReason(file *filesystem.FileInfo, group []*filesystem.FileInfo) string {
	// Verifica se é uma cópia baseada no nome
	for _, other := range group {
		if file != other && detector.IsNameBasedDuplicate(file.Name, other.Name) {
			return "REMOVIDO (cópia por nome)"
		}
	}
	return "REMOVIDO (mais antigo)"
}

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

// saveOutputFile salva a lista de arquivos deletados em um arquivo
func saveOutputFile(filename string, deletedFiles []DeletedFileInfo, dryRun bool) error {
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
