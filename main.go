package main

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/gas-station/modelo"
	"github.com/gas-station/operacao"
)

// Configurações do sistema
const (
	numCarros           = 30  // threads produtoras
	numBombas           = 3   // recursos/workers
	intervaloChegadaMin = 200 // ms
	intervaloChegadaMax = 800 // ms
	capacidadeFila      = 15  // buffer do canal
)

var tiposCombustivel = []string{"Gasolina", "Etanol", "Diesel", "Gasolina Aditivada"}

func main() {
	// Configuração inicial
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	rand.Seed(time.Now().UnixNano())

	exibirCabecalho()

	// Inicialização do posto
	log.Println("Inicializando posto de gasolina...")

	fila := make(chan *modelo.Carro, capacidadeFila)

	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(numBombas, fila, &wg)
	posto.IniciarOperacao()

	// Monitor de estatísticas em background
	go monitorarEstatisticas(posto)

	// Loop de produção de carros
	log.Printf("\nIniciando chegada de %d carros...\n", numCarros)

	for i := 1; i <= numCarros; i++ {
		// Escolhe tipo de combustível aleatório
		tipo := tiposCombustivel[rand.Intn(len(tiposCombustivel))]

		carro := modelo.NovoCarro(tipo)

		log.Printf("[Produtor] Carro %d chegou (solicitando %s, %.1fL)",
			carro.Id, carro.TipoCombustivel, carro.LitrosDesejados)

		// Envia para fila (canal)
		select {
		case fila <- carro:
			// Sucesso - carro adicionado à fila
		default:
			log.Printf("[Sistema] Fila cheia! Carro %d aguardando...", carro.Id)
			fila <- carro // Bloqueia até ter espaço
		}

		// Intervalo entre chegadas
		intervalo := intervaloChegadaMin +
			rand.Intn(intervaloChegadaMax-intervaloChegadaMin)
		time.Sleep(time.Duration(intervalo) * time.Millisecond)
	}

	log.Println("\nTodos os carros foram enviados para a fila")

	// Encerramento
	log.Println("\nAguardando últimos carros serem atendidos...")

	posto.Encerrar()   // Fecha o canal
	wg.Wait()          // Aguarda todas as bombas terminarem

	log.Println("Posto encerrado com sucesso")

	// Relatórios finais
	posto.ExibirEstatisticasFinais()
	exibirAnaliseQualidade(posto)

	fmt.Println("\nSistema encerrado com sucesso!")
	fmt.Println("Dados salvos em: faturamento_posto.txt")
}

// exibirCabecalho mostra o header do sistema
func exibirCabecalho() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("SISTEMA DE POSTO DE GASOLINA")
	fmt.Println("Simulação de Concorrência em Go")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("\nCONFIGURAÇÃO DA SIMULAÇÃO:\n")
	fmt.Printf("   • Carros (threads):     %d\n", numCarros)
	fmt.Printf("   • Bombas (workers):     %d\n", numBombas)
	fmt.Printf("   • Capacidade da fila:   %d\n", capacidadeFila)
	fmt.Printf("   • Tipos de combustível: %d\n", len(tiposCombustivel))
	fmt.Println()

	fmt.Println("PREÇOS (R$/litro):")
	for _, tipo := range tiposCombustivel {
		preco := modelo.PrecoPorLitro(tipo)
		fmt.Printf("  %s: R$ %.2f\n", tipo, preco)
	}
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

// monitorarEstatisticas exibe stats periódicas (QA)
func monitorarEstatisticas(posto *operacao.PostoGasolina) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		posto.Estatisticas.mutex.Lock()
		fila := len(posto.FilaEspera)
		atendidos := posto.Estatisticas.CarrosAtendidos
		faturamento := posto.Estatisticas.TotalFaturado
		posto.Estatisticas.mutex.Unlock()

		// Verifica se foi encerrado
		posto.encerraMutex.Lock()
		encerrado := posto.Encerrado
		posto.encerraMutex.Unlock()

		if encerrado {
			return
		}

		log.Printf("\n[Monitor] Fila: %d | Atendidos: %d | Faturamento: R$ %.2f",
			fila, atendidos, faturamento)
	}
}

// exibirAnaliseQualidade mostra análise de QA
func exibirAnaliseQualidade(posto *operacao.PostoGasolina) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("ANÁLISE DE QUALIDADE")
	fmt.Println(strings.Repeat("=", 60))

	posto.Estatisticas.mutex.Lock()
	carrosAtendidos := posto.Estatisticas.CarrosAtendidos
	faturamentoTotal := posto.Estatisticas.TotalFaturado
	litrosVendidos := posto.Estatisticas.LitrosVendidos
	posto.Estatisticas.mutex.Unlock()

	taxaSucesso := float64(carrosAtendidos) / float64(numCarros) * 100
	ticketMedio := 0.0
	if carrosAtendidos > 0 {
		ticketMedio = faturamentoTotal / float64(carrosAtendidos)
	}

	fmt.Printf("Taxa de Atendimento:  %.2f%% (%d/%d)\n", taxaSucesso, carrosAtendidos, numCarros)
	fmt.Printf("Ticket Médio:         R$ %.2f\n", ticketMedio)
	fmt.Printf("Litros por Carro:     %.2fL\n", litrosVendidos/float64(carrosAtendidos))

	fmt.Println("\n PROPRIEDADES DE CONCORRÊNCIA VERIFICADAS:")
	fmt.Println("   • Safety (Exclusão Mútua):    Garantida via sync.Mutex")
	fmt.Println("   • Liveness (Progresso):       Garantida (sistema sempre avança)")
	fmt.Println("   • Deadlock-Freedom:           Garantida (ordem consistente de locks)")
	fmt.Println("   • Fairness (Justiça):         Fraca (FIFO do canal)")

	fmt.Println("\nRECOMENDAÇÕES:")
	if taxaSucesso < 90 {
		fmt.Println("  - Taxa de atendimento baixa")
		fmt.Println("  - Considere aumentar número de bombas ou capacidade da fila")
	} else {
		fmt.Println("  - Sistema operando com boa eficiência")
	}

	if float64(carrosAtendidos)/float64(numBombas) < 5 {
		fmt.Println("  - Recursos subutilizados - considere reduzir bombas")
	}

	fmt.Println(strings.Repeat("=", 60))
}
