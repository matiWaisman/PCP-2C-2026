package main

import (
	"fmt"
	"math/rand"
	"time"
)

// En este caso usamos el mismo struct para representar pedidos de faros y carrocerias porque no hace
// falta diferenciarlos a fines de este ejercicio.
type Pedido struct {
	colaboradorID int           // Se utiliza para el print en el método Victoria
	terminado     chan struct{} // Avisa que Victoria recibió la pieza.
}

type Taller struct {
	faros       chan Pedido
	carrocerias chan Pedido
}

func NuevoTaller() *Taller {
	var canalFaros chan Pedido = make(chan Pedido)
	var canalCarrocerias chan Pedido = make(chan Pedido)
	return &Taller{
		faros:       canalFaros,
		carrocerias: canalCarrocerias,
	}
}

func (t *Taller) TraerFaro(colaboradorID int) {
	var canalRespuesta chan struct{} = make(chan struct{}, 1)
	pedido := Pedido{
		colaboradorID: colaboradorID,
		terminado:     canalRespuesta,
	}
	t.faros <- pedido
	<-canalRespuesta
}

func (t *Taller) TraerCarroceria(colaboradorID int) {
	var canalRespuesta chan struct{} = make(chan struct{}, 1)
	pedido := Pedido{
		colaboradorID: colaboradorID,
		terminado:     canalRespuesta,
	}
	t.carrocerias <- pedido
	<-canalRespuesta
}

func armarUnidad() {
	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
}

func (t *Taller) Victoria(cantidadAutos int) {
	canalFaros := t.faros
	canalCarrocerias := t.carrocerias
	cantidadFarosRecibidos := 0
	autosArmados := 0
	for autosArmados < cantidadAutos {
		if cantidadFarosRecibidos == 2 && canalCarrocerias == nil {
			// Tenemos los materiales para laburar
			armarUnidad()
			autosArmados += 1
			cantidadFarosRecibidos = 0
			canalFaros = t.faros
			canalCarrocerias = t.carrocerias
			if autosArmados == cantidadAutos {
				break
			}
		}
		select {
		case pedido := <-canalFaros:
			cantidadFarosRecibidos += 1
			if cantidadFarosRecibidos == 2 {
				canalFaros = nil
			}
			pedido.terminado <- struct{}{}
			fmt.Printf("Faro recibido de colaborador %d\n", pedido.colaboradorID)

		case pedido := <-canalCarrocerias:
			canalCarrocerias = nil
			pedido.terminado <- struct{}{}
			fmt.Printf("Carroceria recibido de colaborador %d\n", pedido.colaboradorID)
		}
	}
}
