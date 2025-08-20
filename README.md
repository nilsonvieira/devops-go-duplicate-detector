# Detector de Arquivos Duplicados e Pastas Vazias

Um aplicativo em Go para detectar e remover arquivos duplicados baseado no conteúdo (hash SHA-256) e padrões de nomenclatura, além de identificar e remover pastas vazias.

## Características

- **Detecção por conteúdo**: Usa hash SHA-256 para identificar arquivos idênticos
- **Detecção por padrão de nome**: Identifica cópias como "arquivo (2).txt", "arquivo 2.txt", etc.
- **Remoção de pastas vazias**: Nova funcionalidade para limpar diretórios vazios
- **Busca recursiva**: Opção para buscar em subdiretórios
- **Modo dry-run**: Simula a operação sem deletar arquivos
- **Verbose**: Informações detalhadas sobre o processo
- **Relatório de saída**: Salva lista dos arquivos/pastas removidos em arquivo

## Instalação

```bash
go mod tidy
go build -o devops-go-duplicate-detector cmd/main.go
```

## Uso

### Sintaxe básica
```bash
./devops-go-duplicate-detector --directory /caminho/para/diretorio [opções]
```

### Opções disponíveis

- `--directory`: Diretório para busca (obrigatório)
- `--recursive`: Busca recursiva em subdiretórios
- `--dry-run`: Apenas simula sem deletar
- `--verbose`: Informações detalhadas
- `--output`: Arquivo para salvar lista de arquivos/pastas removidos
- `--nil-folders`: Busca e remove apenas pastas vazias (não processa arquivos duplicados)
- `--help`: Exibe ajuda

### Exemplos

#### Detecção de arquivos duplicados
```bash
# Busca simples em um diretório
./devops-go-duplicate-detector --directory /home/user/Downloads

# Busca recursiva
./devops-go-duplicate-detector --directory /home/user/Downloads --recursive

# Simular sem deletar (recomendado primeiro)
./devops-go-duplicate-detector --directory /home/user/Downloads --dry-run --verbose

# Busca recursiva com informações detalhadas
./devops-go-duplicate-detector --directory /home/user/Downloads --recursive --verbose

# Salvar relatório dos arquivos removidos
./devops-go-duplicate-detector --directory /home/user/Downloads --output relatorio.txt
```

#### Remoção de pastas vazias
```bash
# Buscar e remover pastas vazias (dry-run recomendado primeiro)
./devops-go-duplicate-detector --directory /home/user/Downloads --nil-folders --dry-run

# Buscar e remover pastas vazias recursivamente
./devops-go-duplicate-detector --directory /home/user/Downloads --nil-folders --recursive

# Buscar pastas vazias com informações detalhadas
./devops-go-duplicate-detector --directory /home/user/Downloads --nil-folders --verbose --dry-run
```

## Como funciona

### Detecção de arquivos duplicados
1. **Escaneamento**: Percorre o diretório e calcula hash SHA-256 de cada arquivo
2. **Agrupamento**: Agrupa arquivos com hash idêntico
3. **Priorização**: Em cada grupo, identifica qual manter:
   - Remove cópias identificadas pelo nome (ex: "arquivo (2).txt")
   - Entre arquivos "originais", mantém o mais antigo
4. **Remoção**: Delete os arquivos selecionados (ou simula se --dry-run)

### Remoção de pastas vazias
1. **Varredura**: Percorre o diretório identificando pastas sem conteúdo
2. **Listagem**: Exibe todas as pastas vazias encontradas
3. **Remoção**: Remove as pastas vazias (ou simula se --dry-run)
4. **Relatório**: Mostra quantas pastas foram removidas

> **Nota**: O parâmetro `--nil-folders` funciona de forma independente da detecção de duplicados. Quando usado, o programa foca apenas na remoção de pastas vazias e não processa arquivos duplicados.

## Padrões de cópia detectados

- `arquivo (2).txt` - Padrão Windows/macOS
- `arquivo 2.txt` - Numeração sequencial
- `arquivo - Copy.txt` - Cópia em inglês
- `arquivo - Copia.txt` - Cópia em português
- `Copy of arquivo.txt` - Prefixo inglês
- `Copia de arquivo.txt` - Prefixo português

## Estrutura do projeto

```
devops-go-duplicate-detector/
├── cmd/
│   └── main.go              # Ponto de entrada e CLI
├── internal/
│   ├── filesystem/          # Operações de sistema de arquivos
│   │   ├── file_info.go     # Estrutura de informações de arquivo
│   │   └── scanner.go       # Scanner de diretórios
│   └── detector/            # Lógica de detecção de duplicados  
│       └── duplicate_detector.go
├── go.mod                   # Módulo Go
└── README.md               # Documentação
```

## Segurança

- **Use sempre `--dry-run` primeiro** para verificar o que será removido
- O programa mantém sempre o arquivo mais antigo quando não há padrão de nome claro
- Arquivos são comparados por conteúdo (SHA-256), garantindo que apenas duplicatas exatas sejam removidas
- Para pastas vazias, apenas diretórios completamente vazios são removidos
- **Importante**: Pastas vazias são removidas permanentemente - use `--dry-run` para verificar primeiro

## Casos de uso comuns

### Limpeza de Downloads
```bash
# Verificar o que seria removido
./devops-go-duplicate-detector --directory ~/Downloads --recursive --dry-run --verbose

# Remover arquivos duplicados
./devops-go-duplicate-detector --directory ~/Downloads --recursive

# Limpar pastas vazias após remoção
./devops-go-duplicate-detector --directory ~/Downloads --nil-folders --recursive --dry-run
./devops-go-duplicate-detector --directory ~/Downloads --nil-folders --recursive
```

### Organização de backups
```bash
# Encontrar duplicados em backup
./devops-go-duplicate-detector --directory /backup --recursive --output backup-duplicados.txt --dry-run

# Remover apenas pastas vazias de estruturas antigas
./devops-go-duplicate-detector --directory /backup --nil-folders --recursive --verbose
```