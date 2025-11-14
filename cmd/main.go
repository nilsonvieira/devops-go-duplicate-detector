package main

import (
	"log"

	"devops-go-duplicate-detector/internal/config"
	"devops-go-duplicate-detector/internal/filesystem"
	"devops-go-duplicate-detector/internal/operations"
	"devops-go-duplicate-detector/internal/types"
)

func main() {
	// Parse e validação da configuração
	cfg, err := config.ParseFlags()
	if err != nil {
		log.Fatal(err)
	}

	if err := config.ValidateConfig(cfg); err != nil {
		log.Fatal(err)
	}

	// Imprimir informações verbose se solicitado
	config.PrintVerboseInfo(cfg)

	// Criar scanner de arquivos
	fileScanner := filesystem.NewFileScanner()

	// Determinar e executar operação baseada na configuração
	operationType := config.GetOperationType(cfg)

	var result *types.OperationResult

	switch operationType {
	case "remove-by-type":
		result, err = operations.RemoveByType(cfg, fileScanner)
	case "remove-by-name":
		result, err = operations.RemoveByFileName(cfg, fileScanner)
	case "rename":
		result, err = operations.RenameFiles(cfg, fileScanner)
	case "union-folders":
		result, err = operations.UnionFolders(cfg, fileScanner)
	case "delete-duplicates":
		result, err = operations.DeleteDuplicates(cfg, fileScanner)
	case "delete-folders":
		result, err = operations.RemoveFolders(cfg, fileScanner)
	case "remove-empty-folders":
		result, err = operations.RemoveEmptyFolders(cfg, fileScanner)
	default:
		log.Fatal("Operação não reconhecida")
	}

	if err != nil {
		log.Fatalf("Erro ao executar operação %s: %v", operationType, err)
	}

	// Exibir mensagem se a operação não encontrou nada para processar
	if result.Message != "" {
		log.Println(result.Message)
	}
}
