package main

import (
	"strconv"
	"sync"
	"time"
)

func lugares(cant int, disponibles chan<- int, liberados <-chan int) {
	for i := 0; i < cant; i++ {
		disponibles <- i
	}
	for lugar := range liberados {
		disponibles <- lugar
	}
}

type PedidoEstacionamiento struct {
	cliente              string
	lugarEstacionamiento chan int
}

type Estacionamiento struct {
	cliente              string
	lugarEstacionamiento int
}

type ConsultaMonto struct {
	cliente string
	monto   chan int
}

type Pago struct {
	cliente string
	monto   int
	ok      chan bool // true: pago aceptado, false: monto insuficiente
}

func trapito(estacionar <-chan PedidoEstacionamiento, disponibles <-chan int, barra chan<- Estacionamiento) {
	for pedido := range estacionar {
		lugar := <-disponibles
		barra <- Estacionamiento{pedido.cliente, lugar}
		pedido.lugarEstacionamiento <- lugar
		println("Trapito: Hincha", pedido.cliente, "estacionado en lugar", lugar)
	}
}

func barra(trapitos <-chan Estacionamiento, consultas <-chan ConsultaMonto, pagos <-chan Pago, liberados chan<- int) {
	// Diccionario cliente -> {lugar, monto}
	montos := make(map[string]int)
	lugares := make(map[string]int)
	recaudacionTotal := 0
	// Ticker para sumar 1 al monto de cada cliente cada 5 minutos
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case trapito := <-trapitos:
			montos[trapito.cliente] += 1
			lugares[trapito.cliente] = trapito.lugarEstacionamiento
		case consulta := <-consultas:
			consulta.monto <- montos[consulta.cliente]
		case pago := <-pagos:
			if pago.monto < montos[pago.cliente] {
				pago.ok <- false
				continue
			}
			recaudacionTotal += pago.monto
			println("Barra: Hincha", pago.cliente, "pagó", pago.monto, "y se retiró del lugar", lugares[pago.cliente])
			liberados <- lugares[pago.cliente]
			delete(montos, pago.cliente)
			delete(lugares, pago.cliente)
			pago.ok <- true
		case <-ticker.C:
			for cliente := range montos {
				montos[cliente] += 1
			}
		}
	}
}

// verPartido es la función imaginaria que simula al hincha viendo el partido
func verPartido() {}

func hincha(nombre string, estacionar chan<- PedidoEstacionamiento, consultas chan<- ConsultaMonto, pagos chan<- Pago) {
	lugarEstacionamiento := make(chan int)
	estacionar <- PedidoEstacionamiento{nombre, lugarEstacionamiento}
	lugar := <-lugarEstacionamiento
	println("Hincha", nombre, "estacionado en lugar", lugar)
	verPartido()
	// Consultar monto y pagar hasta que la barra acepte
	montoChan := make(chan int)
	ok := make(chan bool)
	var monto int
	for {
		consultas <- ConsultaMonto{nombre, montoChan}
		monto = <-montoChan
		pagos <- Pago{nombre, monto, ok}
		if <-ok {
			break
		}
	}
	println("Hincha", nombre, "pagó", monto, "y se retiró del lugar", lugar)
}

func main() {
	cantTrapitos := 3
	cantLugares := 5
	cantClientes := 10
	disponibles := make(chan int, cantLugares)
	estacionar := make(chan PedidoEstacionamiento)
	avisarBarra := make(chan Estacionamiento)
	liberados := make(chan int)
	consultas := make(chan ConsultaMonto)
	pagos := make(chan Pago)
	go lugares(cantLugares, disponibles, liberados)
	go barra(avisarBarra, consultas, pagos, liberados)
	for i := 0; i < cantTrapitos; i++ {
		go trapito(estacionar, disponibles, avisarBarra)
	}
	var wg sync.WaitGroup
	for i := 0; i < cantClientes; i++ {
		wg.Go(func() {
			hincha("Hincha"+strconv.Itoa(i), estacionar, consultas, pagos)
		})
	}
	wg.Wait()
}
