# Documentação da Arquitetura

## Visão Geral

Este projeto implementa uma ferramenta de gerenciamento de arquivos em Go seguindo princípios de Clean Architecture. A aplicação está estruturada em camadas bem definidas que promovem separação de responsabilidades, testabilidade e manutenibilidade.

## Estrutura de Diretórios

```
devops-go-duplicate-detector/
├── cmd/
│   └── main.go                    # Ponto de entrada da aplicação
├── internal/
│   ├── config/
│   │   └── config.go             # Configuração e parsing de argumentos
│   ├── detector/
│   │   └── duplicate_detector.go  # Detecção de duplicados
│   ├── filesystem/
│   │   ├── file_info.go          # Estrutura de informações de arquivo
│   │   └── scanner.go            # Scanner de arquivos e diretórios
│   ├── operations/
│   │   ├── common.go             # Funções utilitárias comuns
│   │   ├── duplicate_operations.go # Operações de duplicados
│   │   ├── file_operations.go    # Operações de arquivo (tipo, nome, renomear)
│   │   └── folder_operations.go  # Operações de pasta (vazias, união)
│   └── types/
│       └── types.go              # Tipos e estruturas de dados
├── go.mod
├── README.md
└── ARCHITECTURE.md
```

## Arquitetura por Camadas

### 1. Camada de Entrada (cmd/)
**main.go**: Ponto de entrada principal
- Parse de configuração
- Validação de argumentos
- Orquestração das operações
- Tratamento de erros principais

### 2. Camada de Configuração (internal/config/)
**config.go**: Gerenciamento de configuração
- Parsing de flags da linha de comando
- Validação de configurações
- Funções utilitárias de configuração
- Determinação do tipo de operação

### 3. Camada de Tipos (internal/types/)
**types.go**: Definições de tipos
- `Config`: Configuração da aplicação
- `DeletedFileInfo`: Informações de arquivos removidos
- `OperationResult`: Resultado de operações

### 4. Camada de Operações (internal/operations/)
**common.go**: Funções utilitárias compartilhadas
- Formatação de bytes
- Geração de nomes únicos
- Salvamento de logs
- Impressão de resumos

**file_operations.go**: Operações de arquivo
- `RemoveByType()`: Remoção por extensão
- `RemoveByFileName()`: Remoção por nome
- `RenameFiles()`: Renomeação de arquivos de cópia

**duplicate_operations.go**: Operações de duplicados
- `DeleteDuplicates()`: Detecção e remoção de duplicados
- Integração com o detector de duplicados

**folder_operations.go**: Operações de pasta
- `RemoveEmptyFolders()`: Remoção de pastas vazias
- `UnionFolders()`: Mesclagem de pastas duplicadas

### 5. Camada de Sistema de Arquivos (internal/filesystem/)
**scanner.go**: Scanner de arquivos
- Varredura de diretórios
- Cálculo de hashes
- Detecção de pastas vazias

**file_info.go**: Informações de arquivo
- Estrutura de metadados de arquivo

### 6. Camada de Detecção (internal/detector/)
**duplicate_detector.go**: Detecção de duplicados
- Algoritmos de detecção
- Padrões de nomes de cópia
- Seleção de arquivos para remoção

## Princípios Aplicados

### 1. Single Responsibility Principle (SRP)
- Cada pacote tem uma responsabilidade específica
- Funções focadas em uma única tarefa

### 2. Dependency Inversion Principle (DIP)
- Camadas superiores dependem de abstrações
- Injeção de dependências via parâmetros

### 3. Interface Segregation
- Interfaces pequenas e específicas
- Cada operação é independente

### 4. Clean Architecture
- Separação clara entre camadas
- Dependências apontam para dentro
- Regras de negócio isoladas

## Fluxo de Execução

1. main.go realiza parse da configuração
2. config valida e determina tipo de operação
3. main.go instancia o scanner de arquivos
4. main.go chama a operação específica em operations
5. operations utiliza filesystem para varredura
6. operations aplica lógica de negócio específica
7. operations retorna resultado estruturado
8. main.go trata erros e finaliza

## Benefícios da Arquitetura

### Manutenibilidade
- Código organizado e fácil de localizar
- Responsabilidades bem definidas
- Facilita adição de novas funcionalidades

### Testabilidade
- Funções pequenas e focadas
- Dependências injetáveis
- Criação simplificada de testes unitários

### Reutilização
- Funções utilitárias compartilhadas
- Componentes independentes
- Configuração centralizada

### Escalabilidade
- Adição facilitada de novos tipos de operação
- Estrutura preparada para crescimento
- Separação clara de responsabilidades

### Legibilidade
- main.go limpo e focado
- Nomes descritivos de pacotes e funções
- Fluxo de execução claro

## Padrões de Design Utilizados

### Strategy Pattern
Cada operação (RemoveByType, RenameFiles, etc.) implementa uma estratégia específica de processamento de arquivos.

### Factory Pattern
O módulo config determina qual operação instanciar baseado nos parâmetros fornecidos.

### Dependency Injection
O FileScanner é injetado nas operações, facilitando testes e manutenção.

### Command Pattern
Cada operação encapsula uma ação específica com seus parâmetros e lógica de execução.

## Extensibilidade

Para adicionar uma nova operação:

1. Definir novos tipos em `types.go` se necessário
2. Criar função de operação em `operations/`
3. Adicionar case no switch de `main.go`
4. Incluir validação em `config.go`
5. Atualizar documentação

Exemplo de estrutura para nova operação:
```
func NewOperation(cfg *types.Config, scanner *filesystem.FileScanner) (*types.OperationResult, error) {
    // Implementação da nova operação
    return result, nil
}
```

## Considerações de Performance

### Hash Calculation
O cálculo de hash SHA-256 é otimizado para processar arquivos de forma eficiente, lendo em chunks quando necessário.

### Memory Management
A aplicação é projetada para processar grandes volumes de arquivos sem consumo excessivo de memória.

### Concurrent Processing
Estrutura preparada para implementação de processamento concorrente quando necessário.

## Padrões de Código

### Naming Conventions
- Pacotes: nomes curtos e descritivos
- Funções: verbos que descrevem a ação
- Tipos: nomes substantivos claros
- Variáveis: nomes expressivos e contextuais

### Error Handling
- Retorno de erros tipados
- Mensagens de erro descritivas
- Tratamento em camadas apropriadas

### Documentation
- Comentários em funções públicas
- Documentação de pacotes
- Exemplos de uso quando aplicável