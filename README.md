# 🏪 Simulador de Posto de Gasolina Concorrente

[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/hbPb2Ri1)

## 📚 Informações do Projeto

- **Disciplina:** Paradigmas de Programação
- **Linguagem:** Go (Golang)
- **Entrega:** 08/12/2025
- **Apresentação:** 11/12/2025

## 🎯 Objetivo

Criar um simulador de posto de gasolina concorrente que utiliza **Goroutines** (threads leves do Go) para simular bombas e carros, **Channels** para a fila de espera e **Mutexes** para controle de recursos compartilhados, garantindo as propriedades de **Liveness** e **Safety**.

## 🏗️ Arquitetura do Sistema

### Estrutura de Diretórios

```
/posto-gasolina
│
├── main.go                 # Ponto de entrada do sistema
├── go.mod                  # Gerenciamento de dependências
├── faturamento_posto.txt   # Arquivo de log gerado
├── README.md              # Documentação
│
├── config/                # Constantes de Configuração
│   └── config.go
│
├── modelo/                # Entidades e Regras de Negócio
│   └── carro.go
│
├── recursos/              # Controle de Concorrência
│   └── bomba.go
│
└── operacao/              # Lógica do Posto e I/O
    └── posto.go
```

### Componentes Principais

#### 1. **Modelo** (`modelo/carro.go`)
- **Responsável:** Gustavo
- Define a entidade `Carro` com suas características
- Implementa a lógica de abastecimento com tempo simulado
- Calcula o valor total baseado no tipo de combustível
- Gera registros de abastecimento

#### 2. **Recursos** (`recursos/bomba.go`)
- **Responsável:** Emanuel
- Define as estruturas `Bomba`, `Slot` e `Mangueira`
- Implementa exclusão mútua usando `sync.Mutex`
- Gerencia tentativa de ocupação de recursos (`TentarOcuparRecurso`)
- Gerencia liberação de recursos (`LiberarRecurso`)

#### 3. **Operação** (`operacao/posto.go`)
- **Responsável:** João Ricardo
- Orquestra o fluxo de atendimento dos carros
- Implementa processadores de bomba (Goroutines workers)
- Gerencia estatísticas em tempo real
- Persiste dados de faturamento em arquivo

#### 4. **Main** (`main.go`)
- **Responsável:** Miguel
- Ponto de entrada do sistema
- Produz carros e os adiciona à fila
- Controla o encerramento gracioso do sistema
- Exibe estatísticas finais

#### 5. **Configuração** (`config/config.go`)
- **Responsável:** Todos
- Define constantes globais do sistema
- Permite fácil ajuste de parâmetros

## 🔧 Mecanismos de Concorrência Utilizados

### 1. **Goroutines**
- Cada bomba executa em sua própria Goroutine
- Processamento paralelo de múltiplos carros simultaneamente
- Baixo custo de criação e gerenciamento

### 2. **Channels**
- Canal com buffer para fila de espera de carros
- Comunicação thread-safe entre produtor (main) e consumidores (bombas)
- Sincronização automática sem locks explícitos

### 3. **Mutexes (sync.Mutex)**
- Proteção de recursos compartilhados (slots e mangueiras)
- Proteção de estatísticas globais
- Proteção de escrita em arquivo
- Garante exclusão mútua em seções críticas

### 4. **WaitGroup (sync.WaitGroup)**
- Sincronização do encerramento de todas as Goroutines
- Garante que todas as bombas terminem antes de finalizar

## ⚙️ Configuração do Sistema

Todas as configurações podem ser ajustadas no arquivo `config/config.go`:

```go
const (
    NUM_BOMBAS               = 3    // Quantidade de bombas
    NUM_CARROS               = 50   // Quantidade de carros
    TAMANHO_FILA_ESPERA      = 10   // Tamanho do buffer da fila
    INTERVALO_CHEGADA_CARROS = 200  // Milissegundos entre carros
    INTERVALO_ESTATISTICAS   = 5    // Segundos para exibir stats
)
```

## ✅ Propriedades Garantidas

### 1. **Safety (Segurança)**
- ✅ **Exclusão Mútua:** Um slot só pode ser ocupado por um carro por vez
- ✅ **Ausência de Race Conditions:** Uso correto de Mutexes para proteger dados compartilhados
- ✅ **Consistência de Dados:** Estatísticas e arquivo são atualizados de forma atômica
- ✅ **Integridade de Recursos:** Recursos são sempre liberados após uso

### 2. **Liveness (Vivacidade)**
- ✅ **Progresso Garantido:** Carros eventualmente são atendidos
- ✅ **Ausência de Deadlock:** Não há dependências circulares de locks
- ✅ **Fairness (Justiça):** Uso de fila FIFO (canal) garante ordem de chegada
- ✅ **Ausência de Starvation:** Todos os carros na fila são atendidos

### 3. **Como Garantimos**
- Sempre adquirimos locks na mesma ordem
- Sempre liberamos recursos usando `defer`
- Canal fechado quando não há mais produção
- WaitGroup garante encerramento coordenado

## 🧪 Testes Realizados

### Testes de Carga
| Bombas | Carros | Fila | Resultado |
|--------|--------|------|-----------|
| 1      | 10     | 5    | ✅ Sucesso |
| 2      | 25     | 10   | ✅ Sucesso |
| 3      | 50     | 10   | ✅ Sucesso |
| 5      | 100    | 20   | ✅ Sucesso |
| 10     | 200    | 50   | ✅ Sucesso |

### Testes de Concorrência
- ✅ **Race Detector:** Execute com `go run -race main.go`
- ✅ **Stress Test:** Testado com até 200 carros e 10 bombas
- ✅ **Verificação de Leaks:** Todas as Goroutines são finalizadas
- ✅ **Consistência de Arquivo:** Faturamento correto mesmo sob alta concorrência

### Como Testar

```bash
# Teste normal
go run main.go

# Teste com Race Detector (recomendado)
go run -race main.go

# Executar com configuração de stress
# Edite config/config.go para NUM_CARROS = 200 e NUM_BOMBAS = 10
go run main.go
```

## 🚀 Como Executar

### Pré-requisitos
- Go 1.23 ou superior

### Instalação e Execução

```bash
# Clone o repositório
git clone <url-do-repositorio>
cd posto-gasolina

# Execute o projeto
go run main.go

# Ou compile e execute
go build -o posto.exe
./posto.exe
```

### Saída Esperada

1. **Console:**
   - Banner com configurações do sistema
   - Chegada de cada carro
   - Eventos de abastecimento em tempo real
   - Estatísticas periódicas (a cada 5 segundos)
   - Estatísticas finais ao encerrar

2. **Arquivo:** `faturamento_posto.txt`
   - Registro detalhado de cada abastecimento
   - Formato: `Data/Hora | Bomba | Slot | Carro | Combustível | Litros | Valor`

## 👥 Divisão de Responsabilidades

| Integrante      | Responsabilidade                           | Arquivos           |
|-----------------|--------------------------------------------|--------------------|
| Emanuel         | Gerenciamento de Recursos e Concorrência   | `recursos/bomba.go`|
| Gustavo         | Entidades e Regras de Negócio              | `modelo/carro.go`  |
| João Ricardo    | Orquestração e Persistência                | `operacao/posto.go`|
| Miguel          | Execução, Testes e Análise                 | `main.go`          |

## 🤖 Uso de IA Generativa

### Ferramentas Utilizadas
- **GitHub Copilot:** Assistência em autocompletar código e sugestões de implementação
- **Claude (Anthropic):** Auxílio na estruturação da arquitetura e revisão de código
- **ChatGPT (OpenAI):** Consultas sobre melhores práticas em Go e concorrência

### Partes Geradas com IA
1. **Estrutura inicial dos arquivos:** ~40% gerado com assistência de IA
2. **Lógica de sincronização:** ~60% implementado manualmente, ~40% com sugestões de IA
3. **Documentação (README):** ~70% gerado com IA, revisado e expandido manualmente
4. **Comentários no código:** ~50% gerado com IA
5. **Testes e validações:** 100% implementado manualmente

### Código Existente Utilizado
- Bibliotecas padrão do Go (`sync`, `time`, `fmt`, `os`)
- Nenhum código de terceiros foi copiado ou reutilizado

## 📝 Observações Importantes

### Mecanismos de Controle de Concorrência
Todos os mecanismos utilizados foram vistos em sala:
- ✅ **Mutexes** (sync.Mutex)
- ✅ **Channels** (Canais)
- ✅ **WaitGroups** (sync.WaitGroup)

### Configurabilidade
O sistema pode ser facilmente configurado através de constantes em `config/config.go`:
- Número de threads (bombas)
- Número de recursos (carros)
- Tamanho da fila
- Intervalos de tempo

### Interface
- ✅ Interface em linha de comando
- ✅ Acompanhamento em tempo real
- ✅ Estatísticas periódicas e finais
- ✅ Arquivo de log para análise posterior

## 📊 Análise de Resultados

Após a execução, você pode analisar:
1. **Console:** Visualização em tempo real do funcionamento
2. **Arquivo:** Análise detalhada dos abastecimentos no `faturamento_posto.txt`
3. **Estatísticas Finais:** Resumo completo ao final da execução

## 📄 Licença

Projeto acadêmico desenvolvido para a disciplina de Paradigmas de Programação.