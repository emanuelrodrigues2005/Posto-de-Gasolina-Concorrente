package operacao

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora/config"
	"github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora/modelo"
	"github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora/recursos"
)

// Estatisticas mantém o controle do desempenho do posto
type Estatisticas struct {
	TotalFaturado   float64
	LitrosVendidos  float64
	CarrosAtendidos int
	mutex           sync.Mutex
}

// PostoGasolina representa o posto de gasolina completo
type PostoGasolina struct {
	Bombas       []*recursos.Bomba
	FilaEspera   chan *modelo.Carro
	Estatisticas *Estatisticas
	WaitG        *sync.WaitGroup
	ArquivoLock  sync.Mutex
	Encerrado    bool
	encerraMutex sync.Mutex
}

// NovoPostoGasolina cria um novo posto de gasolina
func NovoPostoGasolina(numBombas int, fila chan *modelo.Carro, waitG *sync.WaitGroup) *PostoGasolina {
	bombas := make([]*recursos.Bomba, numBombas)

	for i := 0; i < numBombas; i++ {
		bombas[i] = recursos.NovaBomba(i+1, config.TiposCombustivelDisponiveis)
	}

	return &PostoGasolina{
		Bombas:       bombas,
		FilaEspera:   fila,
		Estatisticas: &Estatisticas{},
		WaitG:        waitG,
		Encerrado:    false,
	}
}

// IniciarOperacao inicia as goroutines de processamento
func (p *PostoGasolina) IniciarOperacao() {
	go p.exibirEstatisticas()

	fmt.Println("Posto Aberto! Iniciando operações...")
	fmt.Printf("Bombas ativas: %d\n\n", len(p.Bombas))

	for _, bomba := range p.Bombas {
		p.WaitG.Add(1)
		go p.processarBomba(bomba)
	}
}

// processarBomba processa carros da fila usando uma bomba específica
func (p *PostoGasolina) processarBomba(bomba *recursos.Bomba) {
	defer p.WaitG.Done()

	for carro := range p.FilaEspera {
		p.atenderCarro(bomba, carro)
	}
}

// atenderCarro tenta atender um carro em uma bomba
func (p *PostoGasolina) atenderCarro(bomba *recursos.Bomba, carro *modelo.Carro) {
	slot, mangueira, conseguiu := bomba.TentarOcuparRecurso(carro.TipoCombustivel)

	if !conseguiu {
		// Se não conseguiu recurso nesta bomba, recoloca o carro na fila
		p.encerraMutex.Lock()
		encerrado := p.Encerrado
		p.encerraMutex.Unlock()

		if !encerrado {
			go func() {
				time.Sleep(50 * time.Millisecond)
				p.FilaEspera <- carro
			}()
		}
		return
	}

	// Abastecer o carro
	registro := carro.Abastecer()

	// Liberar os recursos
	bomba.LiberarRecurso(slot, mangueira)

	// Atualizar estatísticas e salvar faturamento
	p.atualizarEstatisticas(registro)
	p.salvarFaturamento(registro, bomba.Id, slot.Id)

	fmt.Printf("[Bomba %d | Slot %d] Carro %d abasteceu %.1fL de %s (R$ %.2f)\n",
		bomba.Id, slot.Id, carro.Id, registro.Litros, carro.TipoCombustivel, registro.ValorTotal)
}

// atualizarEstatisticas atualiza as estatísticas do posto de forma thread-safe
func (p *PostoGasolina) atualizarEstatisticas(registro *modelo.RegistroAbastecimento) {
	p.Estatisticas.mutex.Lock()
	defer p.Estatisticas.mutex.Unlock()

	p.Estatisticas.TotalFaturado += registro.ValorTotal
	p.Estatisticas.LitrosVendidos += registro.Litros
	p.Estatisticas.CarrosAtendidos++
}

// salvarFaturamento salva o registro de faturamento em arquivo formato CSV
func (p *PostoGasolina) salvarFaturamento(registro *modelo.RegistroAbastecimento, bombaId, slotId int) {
	p.ArquivoLock.Lock()
	defer p.ArquivoLock.Unlock()

	// Verifica se arquivo existe e está vazio para adicionar cabeçalho
	fileInfo, _ := os.Stat("faturamento_posto.txt")
	precisaCabecalho := fileInfo == nil || fileInfo.Size() == 0

	f, erro := os.OpenFile("faturamento_posto.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if erro != nil {
		fmt.Println("Erro ao abrir arquivo de faturamento:", erro)
		return
	}

	defer f.Close()

	// Escreve cabeçalho se arquivo for novo
	if precisaCabecalho {
		cabecalho := "Data_Hora;Bomba;Slot;Carro;Tipo_Combustivel;Litros;Valor_Total\n"
		f.WriteString(cabecalho)
	}

	// Formato CSV (separado por ponto e vírgula)
	linha := fmt.Sprintf("%s;%d;%d;%d;%s;%.2f;%.2f\n",
		registro.DiaHora,
		bombaId,
		slotId,
		registro.CarroId,
		registro.TipoCombustivel,
		registro.Litros,
		registro.ValorTotal,
	)

	if _, erro := f.WriteString(linha); erro != nil {
		fmt.Println("Erro ao escrever no arquivo de faturamento:", erro)
	}
}

// exibirEstatisticas exibe as estatísticas do posto periodicamente
func (p *PostoGasolina) exibirEstatisticas() {
	ticker := time.NewTicker(time.Duration(config.INTERVALO_ESTATISTICAS) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		p.encerraMutex.Lock()
		encerrado := p.Encerrado
		p.encerraMutex.Unlock()

		if encerrado {
			return
		}

		p.Estatisticas.mutex.Lock()
		fmt.Printf("\n========== Estatísticas do Posto ==========\n")
		fmt.Printf("Carros Atendidos: %d\n", p.Estatisticas.CarrosAtendidos)
		fmt.Printf("Litros Vendidos: %.2f L\n", p.Estatisticas.LitrosVendidos)
		fmt.Printf("Total Faturado: R$ %.2f\n", p.Estatisticas.TotalFaturado)
		if p.Estatisticas.CarrosAtendidos > 0 {
			ticketMedio := p.Estatisticas.TotalFaturado / float64(p.Estatisticas.CarrosAtendidos)
			fmt.Printf("Ticket Médio: R$ %.2f\n", ticketMedio)
		}
		fmt.Printf("=============================================\n\n")
		p.Estatisticas.mutex.Unlock()
	}
}

// Encerrar marca o posto como encerrado
func (p *PostoGasolina) Encerrar() {
	p.encerraMutex.Lock()
	p.Encerrado = true
	p.encerraMutex.Unlock()

	close(p.FilaEspera)
}

// ExibirEstatisticasFinais exibe as estatísticas finais do posto
func (p *PostoGasolina) ExibirEstatisticasFinais() {
	p.Estatisticas.mutex.Lock()
	defer p.Estatisticas.mutex.Unlock()

	fmt.Printf("\n\n========== ESTATÍSTICAS FINAIS ==========\n")
	fmt.Printf("Total de Carros Atendidos: %d\n", p.Estatisticas.CarrosAtendidos)
	fmt.Printf("Total de Litros Vendidos: %.2f L\n", p.Estatisticas.LitrosVendidos)
	fmt.Printf("Faturamento Total: R$ %.2f\n", p.Estatisticas.TotalFaturado)
	if p.Estatisticas.CarrosAtendidos > 0 {
		ticketMedio := p.Estatisticas.TotalFaturado / float64(p.Estatisticas.CarrosAtendidos)
		fmt.Printf("Ticket Médio: R$ %.2f\n", ticketMedio)
	}
	fmt.Printf("============================================\n\n")
}

// ObterEstatisticas retorna uma cópia thread-safe das estatísticas
func (p *PostoGasolina) ObterEstatisticas() (carrosAtendidos int, totalFaturado float64, litrosVendidos float64) {
	p.Estatisticas.mutex.Lock()
	defer p.Estatisticas.mutex.Unlock()
	return p.Estatisticas.CarrosAtendidos, p.Estatisticas.TotalFaturado, p.Estatisticas.LitrosVendidos
}

// EstaEncerrado verifica se o posto está encerrado de forma thread-safe
func (p *PostoGasolina) EstaEncerrado() bool {
	p.encerraMutex.Lock()
	defer p.encerraMutex.Unlock()
	return p.Encerrado
}
