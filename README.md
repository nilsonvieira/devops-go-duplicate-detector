# DevOps Go Duplicate Detector

Uma ferramenta robusta em Go para gerenciamento de arquivos e pastas, oferecendo múltiplas funcionalidades de limpeza e organização do sistema de arquivos.

## ✨ Novidades

### 🔥 Remoção Forçada de Pastas (--del --force)
Remova pastas problemáticas, arquivos fantasma do OneDrive/iCloud e metadados órfãos com múltiplas estratégias agressivas:

```bash
# Remover diretórios com timeout do OneDrive
./devops-go-duplicate-detector --directory ~/OneDrive/Downloads --del --recursive --force --verbose
```

**Resolve:**
- Erro "fdopendir: operation timed out"
- Pastas que não respondem no Finder
- Metadados corrompidos de sincronização
- Arquivos com atributos estendidos problemáticos

**Estratégias de remoção:**
1. Remove atributos estendidos (xattr)
2. Tenta remoção padrão
3. Altera permissões e tenta novamente
4. Usa comandos do sistema como último recurso

## Funcionalidades

### Detecção e Remoção de Duplicados
- **Detecção por conteúdo**: Usa hash SHA-256 para identificar arquivos idênticos
- **Detecção por padrão de nome**: Identifica cópias como "arquivo (2).txt", "arquivo 2.txt", etc.
- **Algoritmo inteligente**: Prioriza manter o arquivo original mais antigo

### Operações de Arquivo
- **Remoção por tipo**: Remove todos os arquivos de uma extensão específica
- **Remoção por nome**: Remove arquivo específico por nome
- **Renomeação inteligente**: Normaliza nomes de arquivos de cópia para nome original

### Operações de Pasta
- **Remoção de pastas vazias**: Limpa diretórios sem conteúdo
- **Remoção forçada de pastas**: Remove pastas e subpastas (vazias ou não)
- **Mesclagem de pastas**: Une pastas duplicadas mantendo arquivos únicos
- **Remoção de arquivos fantasma**: Remove metadados órfãos do OneDrive/iCloud com modo força

### Recursos Gerais
- **Busca recursiva**: Opção para processar subdiretórios
- **Modo dry-run**: Simula operações sem realizar alterações
- **Modo verbose**: Informações detalhadas sobre o processo
- **Relatório de saída**: Salva log das operações realizadas

## Instalação

```bash
# Instalar dependências
go mod tidy

# Compilar o projeto
go build -o devops-go-duplicate-detector cmd/main.go

# Verificar instalação
./devops-go-duplicate-detector --help
```

> **Nota**: Se você já tinha uma versão anterior compilada, recompile para ter acesso às novas funcionalidades `--del` e `--force`.

## Uso

### Sintaxe Geral
```bash
./devops-go-duplicate-detector [opções]
```

### Opções Disponíveis

#### Configurações Gerais
- `--directory <path>`: Diretório para busca (obrigatório para a maioria das operações)
- `--recursive`: Busca recursiva em subdiretórios
- `--dry-run`: Simula operações sem realizar alterações
- `--verbose`: Exibe informações detalhadas do processo
- `--output <file>`: Salva relatório das operações em arquivo
- `--force`: Modo agressivo de remoção (remove atributos estendidos, tenta múltiplas estratégias)

#### Operações de Arquivo
- `--del-dup`: Detecta e remove arquivos duplicados
- `--type <ext>`: Remove todos os arquivos com extensão específica
- `--file <name>`: Remove arquivo específico por nome
- `--rename`: Renomeia arquivos de cópia para nome normal

#### Operações de Pasta
- `--nil-folders`: Remove pastas vazias
- `--del`: Remove pastas de forma forçada (vazias ou não)
- `--union-folder <pasta1> <pasta2> ...`: Mescla pastas duplicadas

### Exemplos de Uso

#### Detecção de Duplicados
```bash
# Detectar e remover duplicados (teste primeiro)
./devops-go-duplicate-detector --directory ~/Downloads --del-dup --dry-run --verbose

# Executar remoção de duplicados
./devops-go-duplicate-detector --directory ~/Downloads --del-dup --recursive
```

#### Remoção por Tipo
```bash
# Remover todos os arquivos .iso
./devops-go-duplicate-detector --directory ~/Downloads --type .iso --dry-run

# Remover todos os PDFs recursivamente
./devops-go-duplicate-detector --directory ~/Documents --type pdf --recursive
```

#### Remoção por Nome
```bash
# Remover arquivo específico
./devops-go-duplicate-detector --directory ~/Downloads --file windows.iso

# Buscar arquivo em subdiretórios
./devops-go-duplicate-detector --directory ~/Documents --file documento.pdf --recursive
```

#### Renomeação de Arquivos
```bash
# Normalizar nomes de cópia (teste primeiro)
./devops-go-duplicate-detector --directory ~/Documents --rename --dry-run --verbose

# Executar renomeação
./devops-go-duplicate-detector --directory ~/Documents --rename --recursive
```

#### Operações de Pastas
```bash
# Remover pastas vazias
./devops-go-duplicate-detector --directory ~/Downloads --nil-folders --recursive

# Remover todas as pastas (teste primeiro com dry-run)
./devops-go-duplicate-detector --directory ~/Downloads/temp --del --recursive --dry-run

# Remover pastas com conteúdo
./devops-go-duplicate-detector --directory ~/Downloads/temp --del --recursive

# Mesclar pastas duplicadas no diretório atual
./devops-go-duplicate-detector --union-folder "Pasta Original" "Pasta (1)" "Pasta (2)"

# Mesclar pastas em diretório específico
./devops-go-duplicate-detector --directory ~/Documents --union-folder "Documentos" "Documentos (1)"
```

#### Remoção de Arquivos Fantasma (OneDrive/iCloud)
```bash
# Remover arquivos fantasma do OneDrive (teste primeiro)
./devops-go-duplicate-detector --directory ~/OneDrive/Downloads --del --recursive --force --dry-run --verbose

# Executar remoção com modo força
./devops-go-duplicate-detector --directory ~/OneDrive/Downloads --del --recursive --force --verbose

# Limpar metadados órfãos do iCloud
./devops-go-duplicate-detector --directory ~/Library/Mobile\ Documents --del --recursive --force

# Limpar apenas um subdiretório problemático
./devops-go-duplicate-detector --directory ~/OneDrive/Backup\ a\ tratar --del --force
```

## Como Funciona

### Detecção de Duplicados
1. **Escaneamento**: Calcula hash SHA-256 de cada arquivo no diretório
2. **Agrupamento**: Agrupa arquivos com hash idêntico
3. **Priorização**: Mantém o arquivo mais antigo ou o com nome original
4. **Remoção**: Remove duplicados conforme critério estabelecido

### Remoção por Tipo/Nome
1. **Filtro**: Identifica arquivos que correspondem ao critério
2. **Listagem**: Exibe arquivos que serão processados
3. **Processamento**: Remove arquivos encontrados
4. **Relatório**: Mostra estatísticas da operação

### Renomeação de Arquivos
1. **Detecção**: Identifica arquivos com padrões de cópia no nome
2. **Verificação**: Confere se nome original está disponível
3. **Renomeação**: Altera para nome original ou gera nome único
4. **Confirmação**: Reporta arquivos renomeados

### Mesclagem de Pastas
1. **Análise**: Compara arquivos entre pasta original e duplicadas
2. **Filtragem**: Remove duplicados e move arquivos únicos
3. **Limpeza**: Remove pastas duplicadas após mesclagem
4. **Validação**: Confirma integridade da operação

### Remoção Forçada de Pastas (--del --force)
1. **Coleta**: Identifica todas as pastas no diretório alvo
2. **Análise de tamanho**: Calcula tamanho total (quando possível)
3. **Remoção progressiva**: Usa 4 estratégias em sequência:
   - **Estratégia 1**: Remove atributos estendidos (xattr) do macOS/OneDrive/iCloud
   - **Estratégia 2**: Tenta remoção padrão com `os.RemoveAll`
   - **Estratégia 3**: Altera permissões para 0777 e tenta novamente
   - **Estratégia 4**: Usa comando do sistema `rm -rf` como último recurso
4. **Relatório**: Informa sucessos, falhas e sugere ações para casos persistentes

## Padrões de cópia detectados

- `arquivo (2).txt` - Padrão Windows/macOS
- `arquivo 2.txt` - Numeração sequencial
- `arquivo - Copy.txt` - Cópia em inglês
- `arquivo - Copia.txt` - Cópia em português
- `Copy of arquivo.txt` - Prefixo inglês
- `Copia de arquivo.txt` - Prefixo português

## Arquitetura do Projeto

```
devops-go-duplicate-detector/
├── cmd/
│   └── main.go                     # Ponto de entrada da aplicação
├── internal/
│   ├── config/
│   │   └── config.go              # Gerenciamento de configuração
│   ├── types/
│   │   └── types.go               # Definições de tipos e estruturas
│   ├── operations/
│   │   ├── common.go              # Funções utilitárias compartilhadas
│   │   ├── file_operations.go     # Operações de arquivo
│   │   ├── duplicate_operations.go # Operações de duplicados
│   │   └── folder_operations.go   # Operações de pasta
│   ├── filesystem/
│   │   ├── file_info.go           # Estrutura de informações de arquivo
│   │   └── scanner.go             # Scanner de diretórios e arquivos
│   └── detector/
│       └── duplicate_detector.go  # Algoritmos de detecção de duplicados
├── go.mod                          # Dependências do módulo
├── README.md                       # Documentação principal
└── ARCHITECTURE.md                 # Documentação da arquitetura
```

O projeto segue princípios de Clean Architecture com separação clara de responsabilidades entre as camadas.

## Segurança

- **Use sempre `--dry-run` primeiro** para verificar o que será removido
- O programa mantém sempre o arquivo mais antigo quando não há padrão de nome claro
- Arquivos são comparados por conteúdo (SHA-256), garantindo que apenas duplicatas exatas sejam removidas
- Para pastas vazias, apenas diretórios completamente vazios são removidos
- **Importante**: Pastas são removidas permanentemente - use `--dry-run` para verificar primeiro

### Modo Força (--force)
- **Use com cautela**: O modo `--force` é mais agressivo e pode remover arquivos que estão apenas temporariamente inacessíveis
- **Feche aplicativos**: Antes de usar `--force` em diretórios sincronizados (OneDrive, iCloud), feche as aplicações de sincronização
- **Não requer sudo**: O modo força não usa privilégios administrativos - arquivos protegidos do sistema permanecem seguros
- **Múltiplas estratégias**: Tenta 4 métodos diferentes antes de desistir, reportando falhas claramente
- **Recomendação**: Use `--force` apenas quando tiver certeza de que precisa remover arquivos/pastas problemáticas

## Casos de Uso Comuns

### Limpeza de Downloads
```bash
# 1. Verificar duplicados
./devops-go-duplicate-detector --directory ~/Downloads --del-dup --recursive --dry-run --verbose

# 2. Remover duplicados
./devops-go-duplicate-detector --directory ~/Downloads --del-dup --recursive

# 3. Limpar arquivos temporários
./devops-go-duplicate-detector --directory ~/Downloads --type .tmp --recursive

# 4. Remover pastas vazias
./devops-go-duplicate-detector --directory ~/Downloads --nil-folders --recursive
```

### Organização de Documentos
```bash
# Normalizar nomes de arquivos
./devops-go-duplicate-detector --directory ~/Documents --rename --recursive --dry-run
./devops-go-duplicate-detector --directory ~/Documents --rename --recursive

# Mesclar pastas duplicadas
./devops-go-duplicate-detector --directory ~/Documents --union-folder "Relatórios" "Relatórios (1)"

# Remover arquivos de backup antigos
./devops-go-duplicate-detector --directory ~/Documents --type .bak --recursive
```

### Manutenção de Sistema
```bash
# Limpar logs antigos
./devops-go-duplicate-detector --directory /var/log --type .old --recursive --dry-run

# Encontrar duplicados em backup
./devops-go-duplicate-detector --directory /backup --del-dup --recursive --output backup-report.txt

# Limpeza geral com relatório
./devops-go-duplicate-detector --directory ~/workspace --del-dup --recursive --output cleanup-report.txt
```

### Limpeza de OneDrive/iCloud (Arquivos Fantasma)
```bash
# IMPORTANTE: Feche o OneDrive/iCloud antes de executar!

# 1. Identificar diretórios problemáticos
./devops-go-duplicate-detector --directory ~/OneDrive --del --recursive --dry-run --verbose

# 2. Tentar remoção normal primeiro
./devops-go-duplicate-detector --directory ~/OneDrive/Backup\ a\ tratar --del --recursive

# 3. Se falhar com timeout, usar modo força
./devops-go-duplicate-detector --directory ~/OneDrive/Backup\ a\ tratar --del --recursive --force --verbose

# 4. Verificar se foram removidos
ls -la ~/OneDrive/Backup\ a\ tratar

# 5. Reabrir OneDrive/iCloud após limpeza
open -a OneDrive

# Caso específico: Remover apenas um subdiretório travado
./devops-go-duplicate-detector --directory ~/OneDrive/Downloads/Workspace/Debugs --del --force --verbose
```

**Problemas Comuns Resolvidos:**
- Erro "fdopendir: operation timed out"
- Pastas que não respondem no Finder
- Metadados órfãos de sincronização
- Diretórios que não podem ser deletados manualmente
- Arquivos com atributos estendidos corrompidos

## Performance e Limitações

- **Hash SHA-256**: Garante precisão na detecção de duplicados
- **Memória**: Otimizado para processar grandes volumes de arquivos
- **Velocidade**: Processamento paralelo quando possível
- **Compatibilidade**: Linux, macOS e Windows

### Modo Força (--force)
- **Plataformas**: Funciona melhor em macOS e Linux (usa `xattr` e `rm`)
- **Windows**: Funcionalidade limitada - algumas estratégias não se aplicam
- **Desempenho**: Mais lento devido às múltiplas tentativas de remoção
- **Resiliência**: Continua execução mesmo com diretórios inacessíveis
- **Relatórios**: Fornece feedback detalhado sobre falhas e sucessos

## Solução de Problemas

### Erro "fdopendir: operation timed out"
```bash
# Este erro ocorre com arquivos fantasma do OneDrive/iCloud
# Solução: Use o modo --force
./devops-go-duplicate-detector --directory ~/OneDrive/pasta-problema --del --recursive --force --verbose
```

### Erro "permission denied"
```bash
# Diretórios pulados por permissão são reportados automaticamente
# Solução 1: Verifique permissões manualmente
ls -la caminho/do/diretorio

# Solução 2: Use --force para tentar alterar permissões
./devops-go-duplicate-detector --directory ~/pasta --del --force
```

### Arquivos não são removidos mesmo com --force
```bash
# Se mesmo com --force alguns arquivos persistem:

# 1. Feche todos os aplicativos que possam estar usando os arquivos
killall OneDrive
killall Finder

# 2. Tente novamente
./devops-go-duplicate-detector --directory ~/OneDrive/pasta --del --force --verbose

# 3. Se ainda falhar, siga as sugestões exibidas no relatório final
```

### Verificar o que será removido antes de executar
```bash
# SEMPRE use --dry-run primeiro para ver o que será afetado
./devops-go-duplicate-detector --directory ~/pasta --del --recursive --dry-run --verbose
```

## Desenvolvimento

### Estrutura do Código
- **Clean Architecture**: Separação clara de responsabilidades
- **Testabilidade**: Funções modulares e injeção de dependências  
- **Manutenibilidade**: Código organizado em pacotes específicos
- **Extensibilidade**: Fácil adição de novas funcionalidades

### Contribuição
Para contribuir com o projeto:
1. Faça fork do repositório
2. Crie branch para sua feature
3. Implemente seguindo os padrões existentes
4. Adicione testes se aplicável
5. Submeta pull request com descrição detalhada