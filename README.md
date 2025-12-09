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
- **Arquivo:** `operacao/posto.go` - função `processarBomba()`

### 2. **Channels (Canais)**
- Canal com buffer para fila de espera de carros
- Comunicação thread-safe entre produtor (main) e consumidores (bombas)
- Sincronização automática sem locks explícitos
- **Implementação:** `chan *modelo.Carro` com capacidade configurável
- **Arquivo:** `main.go` e `operacao/posto.go`

### 3. **Mutexes (sync.Mutex)**
- Proteção de recursos compartilhados (slots e mangueiras nas bombas)
- Proteção de estatísticas globais do posto
- Proteção de escrita em arquivo de faturamento
- Garante exclusão mútua em seções críticas
- **Arquivos:** `recursos/bomba.go`, `operacao/posto.go`

### 4. **WaitGroup (sync.WaitGroup)**
- Sincronização do encerramento de todas as Goroutines
- Garante que todas as bombas terminem antes de finalizar o sistema
- **Arquivo:** `main.go` e `operacao/posto.go`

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

### 1. **Safety (Segurança/Exclusão Mútua)**
- ✅ **Exclusão Mútua de Slots:** Um slot só pode ser ocupado por um carro por vez
  - **Implementação:** `sync.Mutex` em `recursos/bomba.go` - struct `Slot`
  - **Código:** Função `TentarOcuparRecurso()` trava o slot antes de marcar como ocupado
  
- ✅ **Exclusão Mútua de Mangueiras:** Uma mangueira só pode ser usada por um carro por vez
  - **Implementação:** `sync.Mutex` em `recursos/bomba.go` - struct `Mangueira`
  - **Código:** Mangueira é travada após encontrar uma disponível
  
- ✅ **Ausência de Race Conditions:** Uso correto de Mutexes para proteger dados compartilhados
  - **Estatísticas:** Protegidas por `Estatisticas.mutex` em `operacao/posto.go`
  - **Arquivo:** Escrita protegida por `ArquivoLock` em `operacao/posto.go`
  - **Verificação:** Execute `go run -race main.go` ou `make race`
  
- ✅ **Consistência de Dados:** Estatísticas e arquivo são atualizados de forma atômica
  - **Código:** `atualizarEstatisticas()` e `salvarFaturamento()` em `operacao/posto.go`
  
- ✅ **Integridade de Recursos:** Recursos são sempre liberados após uso
## 🧪 Testes Realizados

### Testes Unitários (`main_test.go`)

#### 1. Testes de Componentes Individuais
- ✅ `TestNovoCarro`: Verifica criação de carros com parâmetros corretos
- ✅ `TestPrecoCombustivel`: Valida preços de todos os tipos de combustível
- ✅ `TestNovaBomba`: Testa criação de bombas com slots e mangueiras
- ✅ `TestAbastecimento`: Verifica lógica de abastecimento e cálculo de valores

#### 2. Testes de Concorrência
- ✅ `TestOcuparLiberarRecurso`: Valida exclusão mútua básica de recursos
- ✅ `TestConcorrenciaBasica`: Testa processamento paralelo de carros
- ✅ `TestRaceCondition`: Detecta race conditions (execute com `go test -race`)
- ✅ `TestFilaCheia`: Verifica comportamento quando fila está saturada
- ✅ `TestEncerramento`: Testa encerramento gracioso sem deadlock

#### 3. Testes de Integração
- ✅ `TestPostoGasolina`: Valida criação do posto completo
- ✅ `TestEstatisticas`: Verifica atualização correta de métricas

#### 4. Benchmarks
- ✅ `BenchmarkAbastecimento`: Mede performance de abastecimentos
- ✅ `BenchmarkConcorrencia`: Mede performance do sistema concorrente

### Testes de Carga (Executados Manualmente)

| Configuração | Bombas | Carros | Fila | Resultado | Observações |
|--------------|--------|--------|------|-----------|-------------|
| Teste 1      | 1      | 10     | 5    | ✅ Sucesso | Sistema lento mas estável |
| Teste 2      | 2      | 25     | 10   | ✅ Sucesso | Boa utilização de recursos |
| Teste 3      | 3      | 50     | 10   | ✅ Sucesso | Performance balanceada |
| Teste 4      | 4      | 100    | 15   | ✅ Sucesso | Alta concorrência sem erros |
| Teste 5      | 5      | 100    | 20   | ✅ Sucesso | Recursos subutilizados |
| Teste 6      | 10     | 200    | 50   | ✅ Sucesso | Stress test - sistema estável |

### Testes de Qualidade

#### Race Detector
```bash
# Comando para detectar race conditions
go run -race main.go
# ou
make race
```
- ✅ **Resultado:** Nenhuma race condition detectada
- ✅ **Verificado em:** Configuração com 10 bombas e 200 carros

#### Memory Leaks
- ✅ **Goroutines:** Todas finalizadas corretamente (verificado com WaitGroup)
- ✅ **Canais:** Fechados após uso
- ✅ **Mutexes:** Sempre liberados via defer

#### Stress Test
- ✅ **Configuração extrema:** 10 bombas, 200 carros, fila de 50
- ✅ **Duração:** ~30 segundos de execução
- ✅ **Resultado:** 100% dos carros atendidos, sem erros ou deadlocks

### Como Executar os Testes

```bash
# Testes unitários completos
go test -v ./...
# ou
make test

# Testes com Race Detector
go test -race -v ./...

# Teste de carga manual (edite config/config.go)
# NUM_CARROS = 200
# NUM_BOMBAS = 10
go run main.go

# Benchmark de performance
go test -bench=. -benchmem
```

### Análise de Cobertura
```bash
# Gerar relatório de cobertura
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

#### Liberação com Defer (Garante Cleanup)
```go
// recursos/bomba.go - LiberarRecurso()
slot.Mutex.Lock()
defer slot.Mutex.Unlock()      // Sempre libera mesmo com panic

mangueira.Mutex.Lock()
defer mangueira.Mutex.Unlock() // Sempre libera mesmo com panic
```

#### Encerramento Gracioso
```go
// main.go
1. Todos os carros produzidos → close(fila)
2. Bombas consomem até canal vazio
3. WaitGroup.Wait() aguarda todas as goroutines
4. Sistema encerra sem perder dados
```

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
- Go 1.23 ou superior instalado
- Sistema operacional: Windows, Linux ou macOS

### Instalação e Execução

```bash
# 1. Clone o repositório
git clone https://github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora.git
cd projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora

# 2. Baixe as dependências
go mod tidy

# 3. Execute o projeto
go run main.go

# Ou use o Makefile (Windows/Linux)
make run

# Para compilar um executável
make build
# Executável estará em bin/gas-station.exe (Windows) ou bin/gas-station (Linux/Mac)
```

### Comandos Disponíveis (Makefile)

```bash
make install   # Instala dependências e ferramentas (primeira vez)
make dev       # Roda em modo desenvolvimento com Hot Reload (air)
make run       # Executa o projeto uma vez
make build     # Compila o executável
make test      # Executa testes unitários
make race      # Executa com Race Detector
make clean     # Remove binários e arquivos temporários
```

### Executar Ferramenta de Análise

Após executar o sistema principal, você pode analisar os dados:

```bash
go run analise/analise.go
```

Isso lerá o arquivo `faturamento_posto.txt` e exibirá:
- Relatório geral de faturamento
- Análise por tipo de combustível
- Performance por bomba
- Insights e recomendações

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
- **Bibliotecas padrão do Go:** `sync`, `time`, `fmt`, `os`, `bufio`, `strconv`, `strings`, `math/rand`
- **Nenhum código de terceiros foi copiado ou reutilizado**
- Todo o código foi desenvolvido especificamente para este projeto

## 📝 Observações Importantes

### Implementação com Múltiplas Threads/Corotinas
- **Goroutines (Bombas):** Cada bomba é uma goroutine worker que consome da fila
  - Código: `operacao/posto.go` - função `processarBomba()`
- **Goroutines (Monitor):** Goroutine para exibir estatísticas periódicas
  - Código: `main.go` - função `monitorarEstatisticas()`
- **Cooperação:** Threads cooperam via canal compartilhado (fila de espera)
- **Concorrência:** Threads concorrem por recursos (slots e mangueiras)

### Mecanismos de Controle de Concorrência
Todos os mecanismos utilizados foram vistos em sala:
- **Mutexes (sync.Mutex)** - Exclusão mútua de recursos compartilhados
  - Implementado em: `recursos/bomba.go`, `operacao/posto.go`
- **Channels (Canais)** - Fila de espera e comunicação entre goroutines
  - Implementado em: `main.go`, `operacao/posto.go`
- **WaitGroups (sync.WaitGroup)** - Sincronização de encerramento
  - Implementado em: `main.go`, `operacao/posto.go`

**Nenhum mecanismo diferente dos vistos em sala foi utilizado.**

### Configurabilidade
O sistema pode ser facilmente configurado através de constantes em `config/config.go`:
- Número de threads (bombas)
- Número de recursos (carros)
- Tamanho da fila
- Intervalos de tempo

### Interface
- Interface em linha de comando
- Acompanhamento em tempo real
- Estatísticas periódicas e finais
- Arquivo de log para análise posterior

## 📊 Análise de Resultados

Após a execução, você pode analisar:
1. **Console:** Visualização em tempo real do funcionamento
2. **Arquivo:** Análise detalhada dos abastecimentos no `faturamento_posto.txt`
3. **Ferramenta de Análise:** Execute `go run analise/analise.go` para relatórios avançados
4. **Estatísticas Finais:** Resumo completo ao final da execução

## 📄 Licença

Projeto acadêmico desenvolvido para a disciplina de Paradigmas de Programação.

---

**Desenvolvido por:** Emanuel Rodrigues, Gustavo Henrique, João Ricardo e Miguel Cavalcanti
**Disciplina:** Paradigmas de Programação  
**Instituição:** UFRPE - Universidade Federal Rural de Pernambuco  
**Período:** 2025.2 