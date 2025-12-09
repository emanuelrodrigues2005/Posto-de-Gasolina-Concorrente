package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Ferramenta de análise de faturamento
// Lê o arquivo faturamento_posto.txt e exibe relatórios estatísticos

// RegistroFaturamento representa uma linha do arquivo
type RegistroFaturamento struct {
	DataHora        string
	BombaID         int
	SlotID          int
	CarroID         int
	TipoCombustivel string
	Litros          float64
	Valor           float64
}

// EstatisticasAnalise armazena dados agregados
type EstatisticasAnalise struct {
	TotalRegistros      int
	TotalFaturamento    float64
	TotalLitros         float64
	CarrosAtendidos     map[int]bool
	FaturamentoPorTipo  map[string]float64
	LitrosPorTipo       map[string]float64
	AtendimentosPorBomba map[int]int
}

func main() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("FERRAMENTA DE ANÁLISE DE FATURAMENTO")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	// Lê e processa o arquivo gerado pelo sistema principal
	registros, err := lerArquivoFaturamento("faturamento_posto.txt")
	if err != nil {
		fmt.Printf("Erro ao ler arquivo: %v\n", err)
		fmt.Println("Dica: Execute primeiro o 'go run main.go' para gerar o arquivo.")
		return
	}

	if len(registros) == 0 {
		fmt.Println("Arquivo vazio ou sem registros válidos.")
		return
	}

	// Calcula estatísticas
	stats := calcularEstatisticas(registros)

	// Exibe relatórios
	exibirRelatorioGeral(stats)
	exibirRelatorioPorCombustivel(stats)
	exibirRelatorioPorBomba(stats)
	exibirAnaliseComparativa(stats)

	fmt.Println("\nAnálise concluída com sucesso!")
}

// lerArquivoFaturamento lê e faz parse do arquivo de faturamento
func lerArquivoFaturamento(nomeArquivo string) ([]RegistroFaturamento, error) {
	arquivo, err := os.Open(nomeArquivo)
	if err != nil {
		return nil, err
	}
	defer arquivo.Close()

	var registros []RegistroFaturamento
	scanner := bufio.NewScanner(arquivo)
	linhaNum := 0

	for scanner.Scan() {
		linhaNum++
		linha := scanner.Text()

		// Ignora linhas vazias
		if strings.TrimSpace(linha) == "" {
			continue
		}

		// Parse da linha: DataHora | Bomba X | Slot Y | Carro Z | TipoCombustivel | Litros | R$ Valor
		partes := strings.Split(linha, "|")
		if len(partes) < 7 {
			fmt.Printf("⚠️  Linha %d ignorada (formato inválido)\n", linhaNum)
			continue
		}

		registro := RegistroFaturamento{}
		registro.DataHora = strings.TrimSpace(partes[0])

		// Extrai número da bomba
		bombaStr := strings.TrimSpace(partes[1])
		if strings.HasPrefix(bombaStr, "Bomba ") {
			bombaStr = strings.TrimPrefix(bombaStr, "Bomba ")
			if bombaID, err := strconv.Atoi(bombaStr); err == nil {
				registro.BombaID = bombaID
			}
		}

		// Extrai número do slot
		slotStr := strings.TrimSpace(partes[2])
		if strings.HasPrefix(slotStr, "Slot ") {
			slotStr = strings.TrimPrefix(slotStr, "Slot ")
			if slotID, err := strconv.Atoi(slotStr); err == nil {
				registro.SlotID = slotID
			}
		}

		// Extrai número do carro
		carroStr := strings.TrimSpace(partes[3])
		if strings.HasPrefix(carroStr, "Carro ") {
			carroStr = strings.TrimPrefix(carroStr, "Carro ")
			if carroID, err := strconv.Atoi(carroStr); err == nil {
				registro.CarroID = carroID
			}
		}

		registro.TipoCombustivel = strings.TrimSpace(partes[4])

		// Extrai litros
		litrosStr := strings.TrimSpace(partes[5])
		litrosStr = strings.TrimSuffix(litrosStr, " Litros")
		litrosStr = strings.TrimSpace(litrosStr)
		if litros, err := strconv.ParseFloat(litrosStr, 64); err == nil {
			registro.Litros = litros
		}

		// Extrai valor
		valorStr := strings.TrimSpace(partes[6])
		valorStr = strings.TrimPrefix(valorStr, "R$")
		valorStr = strings.TrimSpace(valorStr)
		if valor, err := strconv.ParseFloat(valorStr, 64); err == nil {
			registro.Valor = valor
		}

		registros = append(registros, registro)
	}

	if err := scanner.Err(); err != nil {
		return registros, err
	}

	return registros, nil
}

// calcularEstatisticas processa os registros e gera estatísticas
func calcularEstatisticas(registros []RegistroFaturamento) *EstatisticasAnalise {
	stats := &EstatisticasAnalise{
		CarrosAtendidos:      make(map[int]bool),
		FaturamentoPorTipo:   make(map[string]float64),
		LitrosPorTipo:        make(map[string]float64),
		AtendimentosPorBomba: make(map[int]int),
	}

	for _, reg := range registros {
		stats.TotalRegistros++
		stats.TotalFaturamento += reg.Valor
		stats.TotalLitros += reg.Litros
		stats.CarrosAtendidos[reg.CarroID] = true
		stats.FaturamentoPorTipo[reg.TipoCombustivel] += reg.Valor
		stats.LitrosPorTipo[reg.TipoCombustivel] += reg.Litros
		stats.AtendimentosPorBomba[reg.BombaID]++
	}

	return stats
}

// exibirRelatorioGeral mostra estatísticas gerais
func exibirRelatorioGeral(stats *EstatisticasAnalise) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("RELATÓRIO GERAL")
	fmt.Println(strings.Repeat("=", 60))

	ticketMedio := 0.0
	if len(stats.CarrosAtendidos) > 0 {
		ticketMedio = stats.TotalFaturamento / float64(len(stats.CarrosAtendidos))
	}

	litrosMedio := 0.0
	if len(stats.CarrosAtendidos) > 0 {
		litrosMedio = stats.TotalLitros / float64(len(stats.CarrosAtendidos))
	}

	fmt.Printf("\nFATURAMENTO:\n")
	fmt.Printf("  Total: R$ %.2f\n", stats.TotalFaturamento)
	fmt.Printf("  Ticket Médio: R$ %.2f\n", ticketMedio)

	fmt.Printf("\nVOLUME:\n")
	fmt.Printf("  Total Litros: %.2f L\n", stats.TotalLitros)
	fmt.Printf("  Média/Carro: %.2f L\n", litrosMedio)

	fmt.Printf("\nATENDIMENTO:\n")
	fmt.Printf("   Total Carros:   %d\n", len(stats.CarrosAtendidos))
	fmt.Printf("   Total Registros: %d\n", stats.TotalRegistros)
}

// exibirRelatorioPorCombustivel mostra breakdown por tipo
func exibirRelatorioPorCombustivel(stats *EstatisticasAnalise) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("ANÁLISE POR TIPO DE COMBUSTÍVEL")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	fmt.Printf("%-22s %12s %12s %10s\n", "Tipo", "Faturamento", "Litros", "Preço/L")
	fmt.Println(strings.Repeat("-", 60))

	for tipo, faturamento := range stats.FaturamentoPorTipo {
		litros := stats.LitrosPorTipo[tipo]
		precoMedio := 0.0
		if litros > 0 {
			precoMedio = faturamento / litros
		}

		percentualFat := (faturamento / stats.TotalFaturamento) * 100
		fmt.Printf("%-22s R$ %9.2f  %9.2f L  R$ %.2f  (%.1f%%)\n",
			tipo, faturamento, litros, precoMedio, percentualFat)
	}
}

// exibirRelatorioPorBomba mostra performance de cada bomba
func exibirRelatorioPorBomba(stats *EstatisticasAnalise) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("ANÁLISE POR BOMBA")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	fmt.Printf("%-10s %15s %15s\n", "Bomba", "Atendimentos", "% do Total")
	fmt.Println(strings.Repeat("-", 45))

	for bombaID, atendimentos := range stats.AtendimentosPorBomba {
		percentual := float64(atendimentos) / float64(stats.TotalRegistros) * 100
		fmt.Printf("Bomba %-3d %15d %14.1f%%\n", bombaID, atendimentos, percentual)
	}
}

// exibirAnaliseComparativa mostra insights e comparações
func exibirAnaliseComparativa(stats *EstatisticasAnalise) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("INSIGHTS E RECOMENDAÇÕES")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	// Encontra tipo mais vendido
	tipoMaisVendido := ""
	maiorFaturamento := 0.0
	for tipo, faturamento := range stats.FaturamentoPorTipo {
		if faturamento > maiorFaturamento {
			maiorFaturamento = faturamento
			tipoMaisVendido = tipo
		}
	}

	// Encontra bomba mais utilizada
	bombaMaisUtilizada := 0
	maxAtendimentos := 0
	for bombaID, atendimentos := range stats.AtendimentosPorBomba {
		if atendimentos > maxAtendimentos {
			maxAtendimentos = atendimentos
			bombaMaisUtilizada = bombaID
		}
	}

	fmt.Printf("Combustível Mais Rentável: %s (R$ %.2f)\n", tipoMaisVendido, maiorFaturamento)
	fmt.Printf("Bomba Mais Utilizada: Bomba %d (%d atendimentos)\n", bombaMaisUtilizada, maxAtendimentos)

	// Análise de balanceamento
	fmt.Println("\nBALANCEAMENTO DE BOMBAS:")
	mediaAtendimentos := float64(stats.TotalRegistros) / float64(len(stats.AtendimentosPorBomba))
	for bombaID, atendimentos := range stats.AtendimentosPorBomba {
		desvio := (float64(atendimentos) - mediaAtendimentos) / mediaAtendimentos * 100
		status := "Balanceado"
		if desvio > 20 {
			status = "Acima da média"
		} else if desvio < -20 {
			status = "Abaixo da média"
		}
		fmt.Printf("  Bomba %d: %s (%.1f%% da média)\n", bombaID, status, desvio)
	}

	fmt.Println("\nRECOMENDAÇÕES:")
	if len(stats.FaturamentoPorTipo) > 0 {
		fmt.Printf("  - Focar estratégia de vendas em %s\n", tipoMaisVendido)
	}

	ticketMedio := stats.TotalFaturamento / float64(len(stats.CarrosAtendidos))
	if ticketMedio < 50 {
		fmt.Println("  - Ticket médio baixo - considerar promoções para aumentar volume")
	} else if ticketMedio > 150 {
		fmt.Println("  - Ticket médio alto - boa rentabilidade por cliente")
	}

	// Verifica eficiência
	eficiencia := float64(len(stats.CarrosAtendidos)) / float64(stats.TotalRegistros) * 100
	if eficiencia > 90 {
		fmt.Println("  - Excelente taxa de conversão de atendimentos")
	}
}
