package types

import "time"

// Config representa a configuração da aplicação
type Config struct {
	Directory     string
	Recursive     bool
	DryRun        bool
	Verbose       bool
	OutputFile    string
	NilFolders    bool
	UnionFolders  []string
	DeleteDups    bool
	FileType      string
	FileName      string
	RenameFiles   bool
	DeleteFolders bool
	ForceRemoval  bool
}

// DeletedFileInfo armazena informações sobre arquivos deletados
type DeletedFileInfo struct {
	Path      string
	Size      int64
	Reason    string
	Hash      string
	Timestamp time.Time
}

// OperationResult representa o resultado de uma operação
type OperationResult struct {
	FilesProcessed int
	TotalSize      int64
	DeletedFiles   []DeletedFileInfo
	Success        bool
	Message        string
}
