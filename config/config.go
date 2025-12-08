package config

const (
	NUM_BOMBAS = 4

	NUM_CARROS = 50

	TAMANHO_FILA_ESPERA = 10

	// INTERVALO_CHEGADA_CARROS (em milissegundos)
	// Intervalo entre a chegada de cada carro no posto
	INTERVALO_CHEGADA_CARROS = 200

	// INTERVALO_ESTATISTICAS (em segundos)
	// Intervalo de exibição das estatísticas do posto
	INTERVALO_ESTATISTICAS = 5
)

// TiposCombustivelDisponiveis lista todos os tipos de combustível oferecidos
var TiposCombustivelDisponiveis = []string{
	"Gasolina",
	"Etanol",
	"Diesel",
	"Gasolina Aditivada",
}
