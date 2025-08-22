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
	Directory    string
	Recursive    bool
	DryRun       bool
	Verbose      bool
	OutputFile   string
	NilFolders   bool
	UnionFolders []string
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
		if len(config.UnionFolders) > 0 {
			fmt.Printf("Iniciando mesclagem de pastas: %v\n", config.UnionFolders)
		} else {
			fmt.Printf("Iniciando detecção de duplicados em: %s\n", config.Directory)
			fmt.Printf("Modo recursivo: %t\n", config.Recursive)
		}
		fmt.Printf("Modo dry-run: %t\n", config.DryRun)
		fmt.Printf("Buscar pastas vazias: %t\n", config.NilFolders)
		fmt.Println()
	}

	// Criar instâncias dos serviços
	fileScanner := filesystem.NewFileScanner()

	// Processar union-folder se especificado
	if len(config.UnionFolders) > 0 {
		if err := processUnionFolders(config, fileScanner); err != nil {
			log.Fatalf("Erro ao processar mesclagem de pastas: %v", err)
		}
		return
	}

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
	var unionFoldersFlag string

	flag.StringVar(&config.Directory, "directory", "", "Diretório para busca de duplicados (obrigatório)")
	flag.BoolVar(&config.Recursive, "recursive", false, "Busca recursiva em subdiretórios")
	flag.BoolVar(&config.DryRun, "dry-run", false, "Apenas simula a remoção sem deletar arquivos")
	flag.BoolVar(&config.Verbose, "verbose", false, "Exibe informações detalhadas")
	flag.StringVar(&config.OutputFile, "output", "", "Arquivo para salvar lista de arquivos deletados")
	flag.BoolVar(&config.NilFolders, "nil-folders", false, "Busca e remove pastas vazias")
	flag.StringVar(&unionFoldersFlag, "union-folder", "", "Mescla pastas duplicadas (ex: --union-folder \"A2H SOLUTIONS\" \"A2H SOLUTIONS (1)\")")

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
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --union-folder \"A2H SOLUTIONS\" \"A2H SOLUTIONS (1)\"\n", os.Args[0])
	}

	flag.Parse()

	// Processar argumentos da union-folder
	if unionFoldersFlag != "" {
		// Parse dos argumentos restantes para union-folder
		args := flag.Args()
		if len(args) > 0 {
			config.UnionFolders = append([]string{unionFoldersFlag}, args...)
		} else {
			config.UnionFolders = []string{unionFoldersFlag}
		}
	}

	return config
}

func validateConfig(config *Config) error {
	// Se union-folder está sendo usado, directory não é obrigatório
	if len(config.UnionFolders) == 0 && config.Directory == "" {
		return fmt.Errorf("o parâmetro --directory é obrigatório (ou use --union-folder)")
	}

	// Validar union-folders se especificado
	if len(config.UnionFolders) > 0 {
		if len(config.UnionFolders) < 2 {
			return fmt.Errorf("--union-folder requer pelo menos 2 nomes de pastas")
		}
		// Validar se as pastas existem
		for _, folderName := range config.UnionFolders {
			if folderName == "" {
				return fmt.Errorf("nome de pasta não pode estar vazio")
			}
		}
		return nil
	}

	// Validação normal para directory
	if config.Directory != "" {
		info, err := os.Stat(config.Directory)
		if err != nil {
			return fmt.Errorf("erro ao acessar diretório %s: %v", config.Directory, err)
		}

		if !info.IsDir() {
			return fmt.Errorf("%s não é um diretório", config.Directory)
		}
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

// processUnionFolders processa a mesclagem de pastas duplicadas
func processUnionFolders(config *Config, fileScanner *filesystem.FileScanner) error {
	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("erro ao obter diretório atual: %v", err)
	}

	originalFolder := config.UnionFolders[0]
	duplicateFolders := config.UnionFolders[1:]

	originalPath := filepath.Join(currentDir, originalFolder)

	// Verificar se a pasta original existe
	if _, err := os.Stat(originalPath); os.IsNotExist(err) {
		return fmt.Errorf("pasta original não encontrada: %s", originalPath)
	}

	if config.Verbose {
		fmt.Printf("Pasta original: %s\n", originalPath)
		fmt.Printf("Pastas duplicadas: %v\n", duplicateFolders)
		fmt.Println()
	}

	totalMoved := 0
	totalSize := int64(0)
	var movedFiles []string

	// Processar cada pasta duplicada
	for _, duplicateFolder := range duplicateFolders {
		duplicatePath := filepath.Join(currentDir, duplicateFolder)

		if _, err := os.Stat(duplicatePath); os.IsNotExist(err) {
			fmt.Printf("AVISO: Pasta duplicada não encontrada: %s\n", duplicatePath)
			continue
		}

		if config.Verbose {
			fmt.Printf("Processando pasta: %s\n", duplicatePath)
		}

		// Escanear arquivos na pasta duplicada
		files, err := fileScanner.ScanDirectory(duplicatePath, true)
		if err != nil {
			return fmt.Errorf("erro ao escanear pasta %s: %v", duplicatePath, err)
		}

		// Mover arquivos únicos
		moved, size, err := moveUniqueFiles(originalPath, duplicatePath, files, config.DryRun, config.Verbose)
		if err != nil {
			return fmt.Errorf("erro ao mover arquivos de %s: %v", duplicatePath, err)
		}

		totalMoved += moved
		totalSize += size
		movedFiles = append(movedFiles, fmt.Sprintf("De %s: %d arquivos", duplicateFolder, moved))

		// Remover pasta vazia após movimentação (se não for dry-run)
		if !config.DryRun {
			if err := removeFolderIfEmpty(duplicatePath, config.Verbose); err != nil {
				fmt.Printf("AVISO: Erro ao remover pasta vazia %s: %v\n", duplicatePath, err)
			}
		}
	}

	// Exibir resumo
	fmt.Printf("\nResumo da mesclagem:\n")
	if config.DryRun {
		fmt.Printf("- Arquivos que seriam movidos: %d\n", totalMoved)
		fmt.Printf("- Espaço que seria reorganizado: %s\n", formatBytes(totalSize))
		fmt.Println("- Execute sem --dry-run para realizar a mesclagem")
	} else {
		fmt.Printf("- Arquivos movidos: %d\n", totalMoved)
		fmt.Printf("- Espaço reorganizado: %s\n", formatBytes(totalSize))
	}

	for _, info := range movedFiles {
		fmt.Printf("- %s\n", info)
	}

	return nil
}

// moveUniqueFiles move arquivos únicos de origem para destino
func moveUniqueFiles(originalPath, duplicatePath string, files []*filesystem.FileInfo, dryRun, verbose bool) (int, int64, error) {
	moved := 0
	totalSize := int64(0)

	for _, file := range files {
		// Calcular caminho relativo do arquivo em relação à pasta duplicada
		relPath, err := filepath.Rel(duplicatePath, file.Path)
		if err != nil {
			continue
		}

		// Caminho de destino na pasta original
		destPath := filepath.Join(originalPath, relPath)

		// Verificar se arquivo já existe no destino
		if _, err := os.Stat(destPath); err == nil {
			// Arquivo já existe, comparar hashes
			fileScanner := filesystem.NewFileScanner()
			destHash, err := fileScanner.CalculateFileHash(destPath)
			if err != nil {
				if verbose {
					fmt.Printf("  ERRO ao calcular hash de %s: %v\n", destPath, err)
				}
				continue
			}

			if file.Hash == destHash {
				// Arquivo duplicado, remover da pasta duplicada
				if dryRun {
					fmt.Printf("  SERIA REMOVIDO (duplicado): %s\n", file.Path)
				} else {
					if err := os.Remove(file.Path); err != nil {
						if verbose {
							fmt.Printf("  ERRO ao remover %s: %v\n", file.Path, err)
						}
					} else {
						fmt.Printf("  REMOVIDO (duplicado): %s\n", file.Path)
					}
				}
			} else {
				// Arquivo diferente, mover com novo nome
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
			// Arquivo não existe no destino, mover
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
	// Criar diretórios necessários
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

// removeFolderIfEmpty remove uma pasta se ela estiver vazia
func removeFolderIfEmpty(path string, verbose bool) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		if err := os.Remove(path); err != nil {
			return err
		}
		if verbose {
			fmt.Printf("  PASTA VAZIA REMOVIDA: %s\n", path)
		}
	} else if verbose {
		fmt.Printf("  PASTA NÃO VAZIA (mantida): %s (%d itens restantes)\n", path, len(entries))
	}

	return nil
}
