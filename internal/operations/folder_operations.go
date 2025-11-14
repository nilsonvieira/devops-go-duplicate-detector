package operations

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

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

// RemoveFolders remove pastas de forma forçada (vazias ou não)
func RemoveFolders(cfg *types.Config, fileScanner *filesystem.FileScanner) (*types.OperationResult, error) {
	var foldersToDelete []string
	var totalSize int64
	var skippedDirs []string

	// Coletar todas as pastas
	err := filepath.Walk(cfg.Directory, func(path string, info os.FileInfo, err error) error {
		// Tratar erros de acesso ao diretório/arquivo
		if err != nil {
			if cfg.Verbose {
				fmt.Printf("  AVISO: Erro ao acessar %s: %v\n", path, err)
			}
			skippedDirs = append(skippedDirs, path)
			// Continuar a execução ignorando este caminho
			if info != nil && info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Pular o diretório raiz
		if path == cfg.Directory {
			return nil
		}

		// Se não é recursivo, pular subdiretórios
		if !cfg.Recursive {
			if info.IsDir() && filepath.Dir(path) != cfg.Directory {
				return filepath.SkipDir
			}
		}

		// Adicionar apenas diretórios à lista
		if info.IsDir() {
			foldersToDelete = append(foldersToDelete, path)
		}

		return nil
	})

	// Reportar se houve erros gerais, mas continuar
	if err != nil && len(foldersToDelete) == 0 {
		return nil, fmt.Errorf("erro ao buscar diretórios: %v", err)
	}

	if len(foldersToDelete) == 0 {
		return &types.OperationResult{
			Success: true,
			Message: "Nenhum diretório encontrado para remover.",
		}, nil
	}

	result := &types.OperationResult{
		Success:        true,
		FilesProcessed: len(foldersToDelete),
	}

	// Calcular tamanho total e exibir pastas
	fmt.Printf("\nDiretórios encontrados:\n")
	for _, dir := range foldersToDelete {
		// Calcular tamanho do diretório (com timeout de segurança)
		size, err := calculateDirectorySizeSafe(dir)
		if err != nil {
			if cfg.Verbose {
				fmt.Printf("  AVISO: Erro ao calcular tamanho de %s: %v\n", dir, err)
			}
			size = 0 // Continuar mesmo sem conseguir calcular o tamanho
		}
		totalSize += size

		if cfg.DryRun {
			if size > 0 {
				fmt.Printf("  SERIA REMOVIDO -> %s (%s)\n", dir, formatBytes(size))
			} else {
				fmt.Printf("  SERIA REMOVIDO -> %s (tamanho desconhecido)\n", dir)
			}
		} else {
			if size > 0 {
				fmt.Printf("  REMOVIDO -> %s (%s)\n", dir, formatBytes(size))
			} else {
				fmt.Printf("  REMOVIDO -> %s (tamanho desconhecido)\n", dir)
			}
		}
	}

	result.TotalSize = totalSize

	// Remover pastas (do mais profundo para o mais raso para evitar problemas)
	var failedRemovals []string
	if !cfg.DryRun {
		if cfg.ForceRemoval {
			fmt.Println("\n[MODO FORÇA ATIVADO] - Usando estratégias agressivas de remoção")
		}

		// Ordenar do caminho mais longo para o mais curto
		for i := len(foldersToDelete) - 1; i >= 0; i-- {
			dir := foldersToDelete[i]

			var err error
			if cfg.ForceRemoval {
				// Modo força: tentar múltiplas estratégias
				if cfg.Verbose {
					fmt.Printf("\n  [FORÇA] Processando: %s\n", dir)
				}
				err = forceRemoveDirectory(dir, cfg.Verbose)
			} else {
				// Modo normal
				err = os.RemoveAll(dir)
			}

			if err != nil {
				fmt.Printf("  ERRO ao remover %s: %v\n", dir, err)
				failedRemovals = append(failedRemovals, dir)
				continue
			}

			if cfg.Verbose {
				fmt.Printf("  CONFIRMADO: %s removido com sucesso\n", dir)
			}
		}
	}

	// Exibir resumo
	fmt.Printf("\nResumo da remoção:\n")
	if cfg.DryRun {
		fmt.Printf("- Diretórios que seriam removidos: %d\n", len(foldersToDelete))
		fmt.Printf("- Espaço que seria liberado: %s\n", formatBytes(totalSize))
		fmt.Println("- Execute sem --dry-run para realizar a remoção")
	} else {
		fmt.Printf("- Diretórios removidos: %d\n", len(foldersToDelete))
		fmt.Printf("- Espaço liberado: %s\n", formatBytes(totalSize))
	}

	// Reportar diretórios que foram pulados
	if len(skippedDirs) > 0 {
		fmt.Printf("- Diretórios inacessíveis (pulados): %d\n", len(skippedDirs))
		if cfg.Verbose {
			fmt.Println("\nDiretórios pulados:")
			for _, dir := range skippedDirs {
				fmt.Printf("  - %s\n", dir)
			}
		}
	}

	// Reportar diretórios que falharam na remoção
	if len(failedRemovals) > 0 {
		fmt.Printf("- Diretórios que falharam na remoção: %d\n", len(failedRemovals))
		fmt.Println("\nDiretórios que não puderam ser removidos:")
		for _, dir := range failedRemovals {
			fmt.Printf("  - %s\n", dir)
		}

		// Sugestões de ações manuais
		if cfg.ForceRemoval {
			fmt.Println("\n⚠️  Mesmo com --force, alguns diretórios não puderam ser removidos.")
			fmt.Println("Possíveis ações:")
			fmt.Println("  1. Fechar aplicativos que possam estar usando esses arquivos")
			fmt.Println("  2. Reiniciar o OneDrive: killall OneDrive && open -a OneDrive")
			fmt.Println("  3. Tentar manualmente com sudo (cuidado!)")
			fmt.Println("  4. Resetar completamente o OneDrive")
		} else {
			fmt.Println("\n💡 Dica: Tente novamente com a flag --force para remoção mais agressiva")
			fmt.Printf("   Comando: %s\n", "adicione --force ao comando")
		}
	}

	return result, nil
}

// calculateDirectorySize calcula o tamanho total de um diretório recursivamente
func calculateDirectorySize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

// calculateDirectorySizeSafe calcula o tamanho de um diretório de forma segura,
// ignorando erros de acesso a arquivos/diretórios individuais
func calculateDirectorySizeSafe(path string) (int64, error) {
	var size int64
	var hasErrors bool

	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			// Ignorar erros individuais e continuar
			hasErrors = true
			return nil
		}
		if info != nil && !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	// Se houve erro fatal no Walk, retornar
	if err != nil {
		return 0, err
	}

	// Se houve erros parciais mas conseguimos calcular algum tamanho, retornar o tamanho parcial
	if hasErrors && size == 0 {
		return 0, fmt.Errorf("não foi possível calcular o tamanho")
	}

	return size, nil
}

// removeExtendedAttributes remove atributos estendidos do macOS (xattr)
func removeExtendedAttributes(path string) error {
	cmd := exec.Command("xattr", "-rc", path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("xattr failed: %v, output: %s", err, string(output))
	}
	return nil
}

// forceRemoveDirectory tenta remover um diretório usando múltiplas estratégias
func forceRemoveDirectory(path string, verbose bool) error {
	// Estratégia 1: Remover atributos estendidos primeiro (OneDrive, iCloud, etc)
	if verbose {
		fmt.Printf("    [FORÇA] Removendo atributos estendidos de: %s\n", path)
	}
	_ = removeExtendedAttributes(path) // Ignorar erros aqui

	// Estratégia 2: Tentar remoção normal
	if verbose {
		fmt.Printf("    [FORÇA] Tentando remoção normal: %s\n", path)
	}
	err := os.RemoveAll(path)
	if err == nil {
		return nil // Sucesso!
	}

	if verbose {
		fmt.Printf("    [FORÇA] Remoção normal falhou: %v\n", err)
	}

	// Estratégia 3: Tentar mudar permissões e remover
	if verbose {
		fmt.Printf("    [FORÇA] Tentando alterar permissões: %s\n", path)
	}
	_ = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continuar mesmo com erros
		}
		_ = os.Chmod(p, 0777) // Tentar dar permissão total
		return nil
	})

	err = os.RemoveAll(path)
	if err == nil {
		return nil // Sucesso!
	}

	if verbose {
		fmt.Printf("    [FORÇA] Remoção após chmod falhou: %v\n", err)
	}

	// Estratégia 4: Usar comando rm do sistema (último recurso)
	if verbose {
		fmt.Printf("    [FORÇA] Tentando com comando rm do sistema: %s\n", path)
	}
	cmd := exec.Command("rm", "-rf", path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("todas as estratégias falharam. Último erro: %v, output: %s", err, string(output))
	}

	return nil
}

// forceRemoveFile tenta remover um arquivo usando múltiplas estratégias
func forceRemoveFile(path string, verbose bool) error {
	// Estratégia 1: Remover atributos estendidos
	if verbose {
		fmt.Printf("    [FORÇA] Removendo atributos estendidos de: %s\n", path)
	}
	_ = removeExtendedAttributes(path)

	// Estratégia 2: Tentar remoção normal
	err := os.Remove(path)
	if err == nil {
		return nil
	}

	// Estratégia 3: Mudar permissões e tentar novamente
	if verbose {
		fmt.Printf("    [FORÇA] Tentando alterar permissões: %s\n", path)
	}
	_ = os.Chmod(path, 0777)
	err = os.Remove(path)
	if err == nil {
		return nil
	}

	// Estratégia 4: Usar comando rm
	if verbose {
		fmt.Printf("    [FORÇA] Tentando com comando rm: %s\n", path)
	}
	cmd := exec.Command("rm", "-f", path)
	return cmd.Run()
}

// walkAndForceRemove percorre o diretório e força a remoção de tudo
func walkAndForceRemove(path string, verbose bool) error {
	var failedPaths []string

	// Primeiro, tentar remover todos os arquivos de baixo para cima
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			// Mesmo com erro, tentar processar
			if verbose {
				fmt.Printf("    [FORÇA] Erro ao acessar %s: %v\n", p, err)
			}
		}

		// Não processar o próprio diretório raiz ainda
		if p == path {
			return nil
		}

		return nil
	})

	// Agora remover de baixo para cima usando find
	if verbose {
		fmt.Printf("    [FORÇA] Usando estratégia recursiva de remoção para: %s\n", path)
	}

	// Usar find + rm para remover arquivos primeiro
	cmd := exec.Command("find", path, "-type", "f", "-delete")
	_ = cmd.Run()

	// Depois remover diretórios vazios
	cmd = exec.Command("find", path, "-type", "d", "-empty", "-delete")
	_ = cmd.Run()

	// Finalmente tentar remover o diretório principal
	cmd = exec.Command("rm", "-rf", path)
	output, err := cmd.CombinedOutput()

	if err != nil {
		if verbose {
			fmt.Printf("    [FORÇA] Saída do comando: %s\n", string(output))
		}
		failedPaths = append(failedPaths, path)
	}

	if len(failedPaths) > 0 && err != nil {
		return fmt.Errorf("falha ao remover: %s", strings.Join(failedPaths, ", "))
	}

	return nil
}
