package main

import (
	"sync"
	"testing"
	"time"

	"github.com/gas-station/modelo"
	"github.com/gas-station/operacao"
	"github.com/gas-station/recursos"
)

// Testes unitários do sistema

// TestNovoCarro verifica se o construtor de Carro funciona corretamente
func TestNovoCarro(t *testing.T) {
	tipos := []string{"Gasolina", "Etanol", "Diesel", "Gasolina Aditivada"}

	for _, tipo := range tipos {
		carro := modelo.NovoCarro(tipo)

		if carro == nil {
			t.Errorf("NovoCarro(%s) retornou nil", tipo)
		}

		if carro.TipoCombustivel != tipo {
			t.Errorf("Esperado tipo %s, obteve %s", tipo, carro.TipoCombustivel)
		}

		if carro.Tanque < 5 || carro.Tanque > 20 {
			t.Errorf("Tanque inicial fora do esperado: %.2f", carro.Tanque)
		}

		if carro.LitrosDesejados < 10 || carro.LitrosDesejados > 40 {
			t.Errorf("Litros desejados fora do esperado: %.2f", carro.LitrosDesejados)
		}
	}
}

// TestPrecoCombustivel verifica se os preços estão definidos corretamente
func TestPrecoCombustivel(t *testing.T) {
	precos := map[string]float64{
		"Gasolina":           6.17,
		"Etanol":             4.13,
		"Diesel":             5.33,
		"Gasolina Aditivada": 6.34,
	}

	for tipo, precoEsperado := range precos {
		preco := modelo.PrecoPorLitro(tipo)
		if preco != precoEsperado {
			t.Errorf("Preço de %s: esperado %.2f, obteve %.2f", tipo, precoEsperado, preco)
		}
	}
}

// TestNovaBomba verifica a criação de bombas
func TestNovaBomba(t *testing.T) {
	tipos := []string{"Gasolina", "Etanol", "Diesel", "Gasolina Aditivada"}
	bomba := recursos.NovaBomba(1, tipos)

	if bomba == nil {
		t.Fatal("NovaBomba retornou nil")
	}

	if bomba.Id != 1 {
		t.Errorf("ID da bomba: esperado 1, obteve %d", bomba.Id)
	}

	if len(bomba.Slots) != 2 {
		t.Errorf("Número de slots: esperado 2, obteve %d", len(bomba.Slots))
	}
}

// TestOcuparLiberarRecurso testa a exclusão mútua básica
func TestOcuparLiberarRecurso(t *testing.T) {
	tipos := []string{"Gasolina", "Etanol"}
	bomba := recursos.NovaBomba(1, tipos)

	// Tenta ocupar recurso
	slot, mangueira, sucesso := bomba.TentarOcuparRecurso("Gasolina")

	if !sucesso {
		t.Fatal("Deveria conseguir ocupar recurso livre")
	}

	if slot == nil || mangueira == nil {
		t.Fatal("Slot ou mangueira retornados são nil")
	}

	// Tenta ocupar o mesmo recurso novamente (deve falhar)
	_, _, sucesso2 := bomba.TentarOcuparRecurso("Gasolina")

	if sucesso2 {
		t.Error("Não deveria conseguir ocupar recurso já ocupado")
	}

	// Libera recurso
	bomba.LiberarRecurso(slot, mangueira)

	// Agora deve conseguir ocupar novamente
	_, _, sucesso3 := bomba.TentarOcuparRecurso("Gasolina")

	if !sucesso3 {
		t.Error("Deveria conseguir ocupar recurso após liberar")
	}
}

// TestPostoGasolina testa a criação do posto
func TestPostoGasolina(t *testing.T) {
	fila := make(chan *modelo.Carro, 10)
	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(3, fila, &wg)

	if posto == nil {
		t.Fatal("NovoPostoGasolina retornou nil")
	}

	if len(posto.Bombas) != 3 {
		t.Errorf("Número de bombas: esperado 3, obteve %d", len(posto.Bombas))
	}

	if posto.FilaEspera == nil {
		t.Error("Fila de espera não foi inicializada")
	}

	close(fila)
}

// TestConcorrenciaBasica testa processamento concorrente simples
func TestConcorrenciaBasica(t *testing.T) {
	fila := make(chan *modelo.Carro, 5)
	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(2, fila, &wg)
	posto.IniciarOperacao()

	// Envia alguns carros
	numCarros := 5
	for i := 0; i < numCarros; i++ {
		carro := modelo.NovoCarro("Gasolina")
		fila <- carro
	}

	// Encerra e aguarda
	posto.Encerrar()
	wg.Wait()

	// Verifica se processou carros
	posto.Estatisticas.mutex.Lock()
	atendidos := posto.Estatisticas.CarrosAtendidos
	posto.Estatisticas.mutex.Unlock()

	if atendidos == 0 {
		t.Error("Nenhum carro foi atendido")
	}

	t.Logf("Carros atendidos: %d de %d", atendidos, numCarros)
}

// TestRaceCondition testa se há race conditions básicas
// Execute com: go test -race
func TestRaceCondition(t *testing.T) {
	fila := make(chan *modelo.Carro, 10)
	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(2, fila, &wg)
	posto.IniciarOperacao()

	// Múltiplas goroutines produzindo carros
	var produtores sync.WaitGroup
	produtores.Add(3)

	for p := 0; p < 3; p++ {
		go func() {
			defer produtores.Done()
			for i := 0; i < 5; i++ {
				carro := modelo.NovoCarro("Gasolina")
				fila <- carro
				time.Sleep(10 * time.Millisecond)
			}
		}()
	}

	produtores.Wait()
	posto.Encerrar()
	wg.Wait()

	// Se chegou aqui sem panic, passou no teste de race
	t.Log("Teste de race condition concluído sem erros")
}

// TestFilaCheia testa comportamento quando fila está cheia
func TestFilaCheia(t *testing.T) {
	fila := make(chan *modelo.Carro, 2) // Fila pequena
	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(1, fila, &wg)
	posto.IniciarOperacao()

	// Enche a fila
	fila <- modelo.NovoCarro("Gasolina")
	fila <- modelo.NovoCarro("Etanol")

	// Tenta enviar mais um (não deve bloquear o teste)
	select {
	case fila <- modelo.NovoCarro("Diesel"):
		t.Error("Fila deveria estar cheia")
	default:
		// Esperado - fila cheia
	}

	posto.Encerrar()
	wg.Wait()

	t.Log("Teste de fila cheia concluído")
}

// TestAbastecimento testa o processo de abastecimento
func TestAbastecimento(t *testing.T) {
	carro := modelo.NovoCarro("Gasolina")
	tanqueInicial := carro.Tanque

	registro := carro.Abastecer()

	if registro == nil {
		t.Fatal("Abastecer retornou nil")
	}

	if registro.Litros <= 0 {
		t.Error("Quantidade de litros deveria ser positiva")
	}

	if registro.ValorTotal <= 0 {
		t.Error("Valor total deveria ser positivo")
	}

	if carro.Tanque <= tanqueInicial {
		t.Error("Tanque deveria ter aumentado após abastecimento")
	}

	// Verifica cálculo do valor
	precoEsperado := registro.Litros * modelo.PrecoPorLitro(carro.TipoCombustivel)
	if registro.ValorTotal != precoEsperado {
		t.Errorf("Valor calculado incorreto: esperado %.2f, obteve %.2f",
			precoEsperado, registro.ValorTotal)
	}
}

// TestEstatisticas verifica se as estatísticas são atualizadas
func TestEstatisticas(t *testing.T) {
	fila := make(chan *modelo.Carro, 5)
	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(2, fila, &wg)
	posto.IniciarOperacao()

	// Envia alguns carros
	for i := 0; i < 3; i++ {
		fila <- modelo.NovoCarro("Gasolina")
	}

	// Aguarda processamento
	time.Sleep(500 * time.Millisecond)

	posto.Encerrar()
	wg.Wait()

	// Verifica estatísticas
	posto.Estatisticas.mutex.Lock()
	atendidos := posto.Estatisticas.CarrosAtendidos
	faturamento := posto.Estatisticas.TotalFaturado
	litros := posto.Estatisticas.LitrosVendidos
	posto.Estatisticas.mutex.Unlock()

	if atendidos == 0 {
		t.Error("Estatísticas não foram atualizadas (carros atendidos)")
	}

	if faturamento == 0 {
		t.Error("Estatísticas não foram atualizadas (faturamento)")
	}

	if litros == 0 {
		t.Error("Estatísticas não foram atualizadas (litros)")
	}

	t.Logf("Estatísticas: %d carros, R$ %.2f, %.2f litros",
		atendidos, faturamento, litros)
}

// TestEncerramento testa o encerramento gracioso do sistema
func TestEncerramento(t *testing.T) {
	fila := make(chan *modelo.Carro, 10)
	var wg sync.WaitGroup

	posto := operacao.NovoPostoGasolina(2, fila, &wg)
	posto.IniciarOperacao()

	// Envia alguns carros
	for i := 0; i < 5; i++ {
		fila <- modelo.NovoCarro("Gasolina")
	}

	// Encerra
	posto.Encerrar()

	// Aguarda com timeout
	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		t.Log("Encerramento gracioso concluído com sucesso")
	case <-time.After(5 * time.Second):
		t.Error("Timeout no encerramento - possível deadlock")
	}
}

// BenchmarkAbastecimento benchmark do processo de abastecimento
func BenchmarkAbastecimento(b *testing.B) {
	for i := 0; i < b.N; i++ {
		carro := modelo.NovoCarro("Gasolina")
		carro.Abastecer()
	}
}

// BenchmarkConcorrencia benchmark de processamento concorrente
func BenchmarkConcorrencia(b *testing.B) {
	for i := 0; i < b.N; i++ {
		fila := make(chan *modelo.Carro, 10)
		var wg sync.WaitGroup

		posto := operacao.NovoPostoGasolina(2, fila, &wg)
		posto.IniciarOperacao()

		for j := 0; j < 10; j++ {
			fila <- modelo.NovoCarro("Gasolina")
		}

		posto.Encerrar()
		wg.Wait()
	}
}
