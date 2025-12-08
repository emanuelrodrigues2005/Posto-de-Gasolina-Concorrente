package modelo

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// PrecoPorLitro retorna o preço por litro do combustível
func PrecoPorLitro(tipoCombustivel string) float64 {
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

// Carro representa um veículo que será abastecido
type Carro struct {
	Id              int
	Tanque          float64
	TipoCombustivel string
	LitrosDesejados float64
	Mutex           sync.Mutex
}

var tiposCombustivelValidos = map[string]bool{
	"Gasolina":          true,
	"Etanol":            true,
	"Diesel":            true,
	"Gasolina Aditivada": true,
}

var (
	idCarroCounter int
	idCarroMutex   sync.Mutex
)

// NovoCarro cria um novo carro com tanque e demanda aleatórios
func NovoCarro(tipoCombustivel string) *Carro {
	idCarroMutex.Lock()
	idCarroCounter++
	id := idCarroCounter
	idCarroMutex.Unlock()

	if !tiposCombustivelValidos[tipoCombustivel] {
		panic("Tipo de combustível inválido para o carro.")
	}

	// Tanque inicial entre 5 e 20 litros
	tanqueInicial := 5.0 + rand.Float64()*15.0
	// Litros desejados entre 10 e 40 litros
	litrosDesejados := 10.0 + rand.Float64()*30.0

	return &Carro{
		Id:              id,
		TipoCombustivel: tipoCombustivel,
		Tanque:          tanqueInicial,
		LitrosDesejados: litrosDesejados,
	}
}

// Abastecer simula o processo de abastecimento do carro
func (c *Carro) Abastecer() *RegistroAbastecimento {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	litros := c.LitrosDesejados
	
	// Ajusta a quantidade se exceder o limite do tanque
	if c.Tanque + litros > 50 {
		litros = 50 - c.Tanque
	}

	// Simula o tempo de abastecimento proporcional aos litros
	tempoAbastecimento := 100 + int(10*litros)
	time.Sleep(time.Duration(tempoAbastecimento) * time.Millisecond)
	
	c.Tanque += litros

	registro := &RegistroAbastecimento{
		CarroId:         c.Id,
		Litros:          litros,
		TipoCombustivel: c.TipoCombustivel,
		ValorTotal:      litros * PrecoPorLitro(c.TipoCombustivel),
		DiaHora:         time.Now().Format("2006-01-02 15:04:05"),
	}

	return registro
}

// RegistroAbastecimento guarda os dados de um abastecimento realizado
type RegistroAbastecimento struct {
	CarroId         int
	Litros          float64
	TipoCombustivel string
	ValorTotal      float64
	DiaHora         string
}