package detector

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"devops-go-duplicate-detector/internal/filesystem"
)

// DuplicateDetector é responsável por detectar arquivos duplicados
type DuplicateDetector struct {
	copyPatterns []*regexp.Regexp
}

// NewDuplicateDetector cria uma nova instância do DuplicateDetector
func NewDuplicateDetector() *DuplicateDetector {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`^(.+?)\s+\(\d+\)(\.[^.]+)?$`),       // arquivo (2).txt
		regexp.MustCompile(`^(.+?)\s+\d+(\.[^.]+)?$`),           // arquivo 2.txt
		regexp.MustCompile(`^(.+?)\s+-\s+[Cc]opy(\.[^.]+)?$`),   // arquivo - Copy.txt
		regexp.MustCompile(`^(.+?)\s+-\s+[Cc]opia(\.[^.]+)?$`),  // arquivo - Copia.txt
		regexp.MustCompile(`^[Cc]opy\s+of\s+(.+?)(\.[^.]+)?$`),  // Copy of arquivo.txt
		regexp.MustCompile(`^[Cc]opia\s+de\s+(.+?)(\.[^.]+)?$`), // Copia de arquivo.txt
	}

	return &DuplicateDetector{
		copyPatterns: patterns,
	}
}

// FindDuplicates encontra grupos de arquivos duplicados baseado no hash
func (dd *DuplicateDetector) FindDuplicates(files []*filesystem.FileInfo) map[string][]*filesystem.FileInfo {
	hashGroups := make(map[string][]*filesystem.FileInfo)

	// Agrupar arquivos por hash
	for _, file := range files {
		hashGroups[file.Hash] = append(hashGroups[file.Hash], file)
	}

	// Filtrar apenas grupos com mais de um arquivo
	duplicates := make(map[string][]*filesystem.FileInfo)
	for hash, group := range hashGroups {
		if len(group) > 1 {
			duplicates[hash] = group
		}
	}

	return duplicates
}

// SelectFilesToDelete seleciona quais arquivos devem ser deletados em um grupo de duplicados
func (dd *DuplicateDetector) SelectFilesToDelete(files []*filesystem.FileInfo) []*filesystem.FileInfo {
	if len(files) <= 1 {
		return nil
	}

	// Separar originais de cópias baseado no nome
	var originals []*filesystem.FileInfo
	var copies []*filesystem.FileInfo

	for _, file := range files {
		if dd.isLikelyCopy(file.Name) {
			copies = append(copies, file)
		} else {
			originals = append(originals, file)
		}
	}

	var toDelete []*filesystem.FileInfo

	// Se há cópias identificadas pelo nome, deletar todas elas
	if len(copies) > 0 {
		toDelete = append(toDelete, copies...)
	}

	// Se sobrou mais de um "original", manter o mais antigo
	if len(originals) > 1 {
		sort.Slice(originals, func(i, j int) bool {
			return originals[i].ModTime.Before(originals[j].ModTime)
		})
		// Manter o primeiro (mais antigo), deletar o resto
		toDelete = append(toDelete, originals[1:]...)
	}

	// Se não há originais claros, manter o mais antigo
	if len(originals) == 0 {
		allFiles := make([]*filesystem.FileInfo, len(files))
		copy(allFiles, files)
		sort.Slice(allFiles, func(i, j int) bool {
			return allFiles[i].ModTime.Before(allFiles[j].ModTime)
		})
		// Manter o primeiro (mais antigo), deletar o resto
		toDelete = allFiles[1:]
	}

	return toDelete
}

// isLikelyCopy verifica se o nome do arquivo indica que é uma cópia
func (dd *DuplicateDetector) isLikelyCopy(filename string) bool {
	for _, pattern := range dd.copyPatterns {
		if pattern.MatchString(filename) {
			return true
		}
	}
	return false
}

// IsNameBasedDuplicate verifica se dois nomes de arquivo indicam que são duplicados
func IsNameBasedDuplicate(name1, name2 string) bool {
	// Remove extensões para comparação
	base1 := strings.TrimSuffix(name1, filepath.Ext(name1))
	base2 := strings.TrimSuffix(name2, filepath.Ext(name2))

	patterns := []string{
		` \(\d+\)$`,    // arquivo (2)
		` \d+$`,        // arquivo 2
		` - [Cc]opy$`,  // arquivo - Copy
		` - [Cc]opia$`, // arquivo - Copia
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if re.MatchString(base1) {
			original := re.ReplaceAllString(base1, "")
			if original == base2 {
				return true
			}
		}
		if re.MatchString(base2) {
			original := re.ReplaceAllString(base2, "")
			if original == base1 {
				return true
			}
		}
	}

	return false
}
