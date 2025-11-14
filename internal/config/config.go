package config

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"devops-go-duplicate-detector/internal/types"
)

// ParseFlags analisa os argumentos da linha de comando e retorna a configuração
func ParseFlags() (*types.Config, error) {
	config := &types.Config{}
	var unionFoldersFlag string

	flag.StringVar(&config.Directory, "directory", "", "Diretório para busca (obrigatório para --del-dup, --nil-folders, --type, --file, --rename e --del)")
	flag.BoolVar(&config.Recursive, "recursive", false, "Busca recursiva em subdiretórios")
	flag.BoolVar(&config.DryRun, "dry-run", false, "Apenas simula a remoção sem deletar arquivos")
	flag.BoolVar(&config.Verbose, "verbose", false, "Exibe informações detalhadas")
	flag.StringVar(&config.OutputFile, "output", "", "Arquivo para salvar lista de arquivos deletados")
	flag.BoolVar(&config.NilFolders, "nil-folders", false, "Busca e remove pastas vazias")
	flag.BoolVar(&config.DeleteDups, "del-dup", false, "Detecta e remove arquivos duplicados")
	flag.StringVar(&config.FileType, "type", "", "Remove todos os arquivos com a extensão especificada (ex: --type .iso)")
	flag.StringVar(&config.FileName, "file", "", "Remove arquivo específico pelo nome (ex: --file windows.iso)")
	flag.BoolVar(&config.RenameFiles, "rename", false, "Renomeia arquivos de cópia para nome normal (remove (1), (2), etc.)")
	flag.BoolVar(&config.DeleteFolders, "del", false, "Remove pastas de forma forçada (vazias ou não)")
	flag.BoolVar(&config.ForceRemoval, "force", false, "Modo agressivo: remove arquivos/pastas fantasma do OneDrive e outros stubborns")
	flag.StringVar(&unionFoldersFlag, "union-folder", "", "Mescla pastas duplicadas (ex: --union-folder \"A2H SOLUTIONS\" \"A2H SOLUTIONS (1)\")")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: %s [opções]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Detecta e remove arquivos duplicados baseado no conteúdo e padrões de nome.\n\n")
		fmt.Fprintf(os.Stderr, "Opções:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExemplos:\n")
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --del-dup\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --type .iso --recursive\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --file windows.iso\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --rename --recursive --verbose\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --nil-folders\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Downloads --del --recursive --dry-run\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/OneDrive --del --recursive --force --verbose\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --directory /home/user/Documents --union-folder \"A2H SOLUTIONS\" \"A2H SOLUTIONS (1)\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --union-folder \"Pasta Original\" \"Pasta Cópia\"\n", os.Args[0])
	}

	flag.Parse()

	// Processar argumentos da union-folder
	if unionFoldersFlag != "" {
		args := flag.Args()
		if len(args) > 0 {
			config.UnionFolders = append([]string{unionFoldersFlag}, args...)
		} else {
			config.UnionFolders = []string{unionFoldersFlag}
		}
	}

	return config, nil
}

// ValidateConfig valida a configuração fornecida
func ValidateConfig(config *types.Config) error {
	// Verificar se pelo menos uma funcionalidade foi especificada
	if len(config.UnionFolders) == 0 && !config.DeleteDups && !config.NilFolders &&
		config.FileType == "" && config.FileName == "" && !config.RenameFiles && !config.DeleteFolders {
		return fmt.Errorf("especifique pelo menos uma funcionalidade: --del-dup, --nil-folders, --type, --file, --rename, --del ou --union-folder")
	}

	// Validar union-folders se especificado
	if len(config.UnionFolders) > 0 {
		if len(config.UnionFolders) < 2 {
			return fmt.Errorf("--union-folder requer pelo menos 2 nomes de pastas")
		}
		for _, folderName := range config.UnionFolders {
			if folderName == "" {
				return fmt.Errorf("nome de pasta não pode estar vazio")
			}
		}

		// Para union-folder, directory é obrigatório se especificado
		if config.Directory != "" {
			if err := validateDirectory(config.Directory); err != nil {
				return err
			}
		}
		return nil
	}

	// Para funcionalidades que precisam de directory, validar se foi especificado
	if (config.DeleteDups || config.NilFolders || config.FileType != "" ||
		config.FileName != "" || config.RenameFiles || config.DeleteFolders) && config.Directory == "" {
		return fmt.Errorf("o parâmetro --directory é obrigatório para --del-dup, --nil-folders, --type, --file, --rename e --del")
	}

	// Validação do diretório se especificado
	if config.Directory != "" {
		if err := validateDirectory(config.Directory); err != nil {
			return err
		}
	}

	return nil
}

// validateDirectory valida se o diretório existe e é válido
func validateDirectory(directory string) error {
	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("erro ao acessar diretório %s: %v", directory, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%s não é um diretório", directory)
	}

	return nil
}

// PrintVerboseInfo imprime informações detalhadas se o modo verbose estiver ativo
func PrintVerboseInfo(config *types.Config) {
	if !config.Verbose {
		return
	}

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

// GetOperationType retorna o tipo de operação baseado na configuração
func GetOperationType(config *types.Config) string {
	switch {
	case config.FileType != "":
		return "remove-by-type"
	case config.FileName != "":
		return "remove-by-name"
	case config.RenameFiles:
		return "rename"
	case len(config.UnionFolders) > 0:
		return "union-folders"
	case config.DeleteDups:
		return "delete-duplicates"
	case config.DeleteFolders:
		return "delete-folders"
	case config.NilFolders:
		return "remove-empty-folders"
	default:
		return "unknown"
	}
}

// NormalizeFileExtension normaliza a extensão do arquivo
func NormalizeFileExtension(ext string) string {
	ext = strings.ToLower(ext)
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}
