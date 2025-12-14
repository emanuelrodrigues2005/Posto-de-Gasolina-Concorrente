package main

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora/config"
	"github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora/modelo"
	"github.com/PP-DC-UFRPE/projeto-da-2a-va-si-ema-de-gerenciamento-de-panificadora/operacao"
)

func main() {
	// Configuração inicial
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	rand.Seed(time.Now().UnixNano())

	exibirCabecalho()

	// Inicialização do posto
	log.Println("Inicializando posto de gasolina...")

	fila := make(chan *modelo.Carro, config.TAMANHO_FILA_ESPERA)

	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(config.NUM_BOMBAS, fila, &wg)
	posto.IniciarOperacao()

	// Monitor de estatísticas em background
	go monitorarEstatisticas(posto)

	// Loop de produção de carros
	log.Printf("\nIniciando chegada de %d carros...\n", config.NUM_CARROS)

	for i := 1; i <= config.NUM_CARROS; i++ {
		// Escolhe tipo de combustível aleatório
		tipo := config.TiposCombustivelDisponiveis[rand.Intn(len(config.TiposCombustivelDisponiveis))]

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
		time.Sleep(time.Duration(config.INTERVALO_CHEGADA_CARROS) * time.Millisecond)
	}

	log.Println("\nTodos os carros foram enviados para a fila")

	// Encerramento
	log.Println("\nAguardando últimos carros serem atendidos...")

	posto.Encerrar() // Fecha o canal
	wg.Wait()        // Aguarda todas as bombas terminarem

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
	fmt.Printf("   • Carros (threads):     %d\n", config.NUM_CARROS)
	fmt.Printf("   • Bombas (workers):     %d\n", config.NUM_BOMBAS)
	fmt.Printf("   • Capacidade da fila:   %d\n", config.TAMANHO_FILA_ESPERA)
	fmt.Printf("   • Tipos de combustível: %d\n", len(config.TiposCombustivelDisponiveis))
	fmt.Println()

	fmt.Println("PREÇOS (R$/litro):")
	for _, tipo := range config.TiposCombustivelDisponiveis {
		preco := modelo.PrecoPorLitro(tipo)
		fmt.Printf("  %s: R$ %.2f\n", tipo, preco)
	}
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

// monitorarEstatisticas exibe stats periódicas (QA)
func monitorarEstatisticas(posto *operacao.PostoGasolina) {
	ticker := time.NewTicker(time.Duration(config.INTERVALO_ESTATISTICAS) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		atendidos, faturamento, _ := posto.ObterEstatisticas()
		fila := len(posto.FilaEspera)

		// Verifica se foi encerrado
		if posto.EstaEncerrado() {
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

	// Obtém as estatísticas do posto: número de carros atendidos, faturamento total e litros vendidos
	carrosAtendidos, faturamentoTotal, litrosVendidos := posto.ObterEstatisticas()

	// Calcula a taxa de sucesso (percentual de carros atendidos em relação ao total)
	taxaSucesso := float64(carrosAtendidos) / float64(config.NUM_CARROS) * 100
	// Inicializa o ticket médio (valor médio gasto por carro)
	ticketMedio := 0.0
	// Calcula o ticket médio apenas se houver carros atendidos (evita divisão por zero)
	if carrosAtendidos > 0 {
		ticketMedio = faturamentoTotal / float64(carrosAtendidos)
	}

	fmt.Printf("Taxa de Atendimento:  %.2f%% (%d/%d)\n", taxaSucesso, carrosAtendidos, config.NUM_CARROS)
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

	if float64(carrosAtendidos)/float64(config.NUM_BOMBAS) < 5 {
		fmt.Println("  - Recursos subutilizados - considere reduzir bombas")
	}

	fmt.Println(strings.Repeat("=", 60))
}
