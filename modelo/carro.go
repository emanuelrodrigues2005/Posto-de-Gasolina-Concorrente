package modelo

import (
	"fmt"
	"sync"
	"time"
)

func precoPorLitro(tipoCombustivel string) float64 {
	switch tipoCombustivel {
	case "Gasolina":
		return 6.17
	case "Etanol":
		return 4.13
	case "Diesel":
		return 5.33
	case "Gasolina Aditivada":
		return 6.34
	default:
		fmt.Printf("Tipo de combustível desconhecido: %s\n", tipoCombustivel)
		return 0.0
	}
}

type Carro struct {
	Id int
	Tanque float64
	TipoCombustivel string
	Mutex sync.Mutex
}

var tiposCombustivelValidos = map[string]bool{
	"Gasolina": true,
	"Etanol": true,
	"Diesel": true,
	"Gasolina Aditivada": true,
}

var (
	idCarroCounter int
	idCarroMutex sync.Mutex
)

func NovoCarro(tipoCombustivel string) *Carro {
	idCarroMutex.Lock()
	idCarroCounter++
	id := idCarroCounter
	idCarroMutex.Unlock()

	if !tiposCombustivelValidos[tipoCombustivel] {
		panic("Tipo de combustível inválido para o carro.")
	}

	return &Carro{
		Id: id,
		TipoCombustivel: tipoCombustivel,
		Tanque: 5.0,
	}
}

func (c *Carro) Abastecer(litros float64) (*RegistroAbastecimento, error) {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	if litros <= 0 {
		return nil, fmt.Errorf("quantidade de litros inválida para abastecimento")
	}

	if c.Tanque+litros > 50 {
		return nil, fmt.Errorf("o tanque do carro não pode exceder 50 litros (atualmente: %.2f)", c.Tanque)
	}

	fmt.Printf("Abastecendo o carro %d com %.2f litros de %s...\n", c.Id, litros, c.TipoCombustivel)
	soneca := 100 + int(10*litros)
	time.Sleep(time.Duration(soneca) * time.Millisecond)
	c.Tanque += litros
	fmt.Println("Carro abastecido com sucesso!")

	registro := &RegistroAbastecimento{
		CarroId: c.Id,
		Litros: litros,
		TipoCombustivel: c.TipoCombustivel,
		ValorTotal: litros * precoPorLitro(c.TipoCombustivel),
		DiaHora: time.Now().Format("2006-01-02 15:04:05"),
	}

	return registro, nil
}

type RegistroAbastecimento struct {
	CarroId int
	Litros float64
	TipoCombustivel string
	ValorTotal float64
	DiaHora string
}

func NovoRegistroAbastecimento(carroId int, tipoCombustivel string, litrosAbastecidos float64, valorTotal float64) *RegistroAbastecimento {
	return &RegistroAbastecimento{
		CarroId: carroId,
		Litros: litrosAbastecidos,
		TipoCombustivel: tipoCombustivel,
		ValorTotal: valorTotal,
		DiaHora: time.Now().Format("2006-01-02 15:04:05"),
	}
}