package main

import (
	"math/rand"
	"time"
)

func verPartido() {
	// Simula ver el partido durante un tiempo aleatorio entre 1 y 5 segundos.
	duracion := time.Second + time.Duration(rand.Int63n(int64(4*time.Second)))
	time.Sleep(duracion)
}

type MensajeHinchaLugar struct {
	patente        int
	canalRespuesta chan int
}

type TipoPedido string

const (
	Alta TipoPedido = "Alta"
	Baja TipoPedido = "Baja"
)

type MensajeABarraAlta struct {
	patente int
}

type MensajeAHinchaIrse struct {
	precio         int
	canalParaPagar chan MensajeHinchaPagar
}

type MensajeHinchaPagar struct {
	patente            int
	pago               int
	canalParaResponder chan bool
}

type MensajeABarraIrse struct {
	patente int
	canal   chan MensajeAHinchaIrse
}

type MensajeADisponibles struct {
	patente        int
	canalRespuesta chan int
}

// asignarLugar reserva el primer lugar libre y lo registra para la patente.
// Precondicion: hay al menos un lugar libre.
func asignarLugar(lugares []bool, lugaresPorPatente map[int]int, patente int) {
	for lugar, ocupado := range lugares {
		if !ocupado {
			lugares[lugar] = true
			lugaresPorPatente[patente] = lugar
			return
		}
	}
}

// liberarLugar libera la posicion de la patente y elimina su registro.
// Precondicion: la patente tiene un lugar asignado.
func liberarLugar(lugares []bool, lugaresPorPatente map[int]int, patente int) {
	lugar := lugaresPorPatente[patente]
	lugares[lugar] = false
	delete(lugaresPorPatente, patente)
}

func disponibles(capacidad int, canalAltas chan MensajeADisponibles, canalBajas chan MensajeADisponibles, canalConBarra chan MensajeABarraAlta) {
	lugares := make([]bool, capacidad) // true indica que el lugar esta ocupado.
	lugaresPorPatente := make(map[int]int)
	lugaresLibres := capacidad
	miCanalAltas := canalAltas
	for {
		if lugaresLibres == 0 {
			miCanalAltas = nil
		} else {
			miCanalAltas = canalAltas
		}
		select {
		case pedidoAlta := <-miCanalAltas:
			// Las altas solo estan habilitadas si hay un lugar libre.
			asignarLugar(lugares, lugaresPorPatente, pedidoAlta.patente)
			lugaresLibres -= 1
			// Primero le aviso a la barra quien estaciona.
			canalConBarra <- MensajeABarraAlta{
				patente: pedidoAlta.patente,
			}
			// Le mando al trapito el lugar asignado
			pedidoAlta.canalRespuesta <- lugaresPorPatente[pedidoAlta.patente]
		case pedidoBaja := <-canalBajas:
			liberarLugar(lugares, lugaresPorPatente, pedidoBaja.patente)
			lugaresLibres += 1
		}
	}
}

func trapito(canalConHinchas chan MensajeHinchaLugar, canalConDisponibles chan MensajeADisponibles) {
	var canal chan int = make(chan int)
	for {
		mensajeHincha := <-canalConHinchas
		canalConDisponibles <- MensajeADisponibles{
			patente:        mensajeHincha.patente,
			canalRespuesta: canal,
		}
		lugarRecibido := <-canal
		mensajeHincha.canalRespuesta <- lugarRecibido
	}
}

func calcularPrecio(diccionario map[int]int, patente int) int {
	llegada := diccionario[patente]
	segundosTranscurridos := int(time.Now().Unix()) - llegada
	return 1 + segundosTranscurridos/(5*60)
}

func barra(canalConDisponiblesParaAltas chan MensajeABarraAlta, canalConHinchaParaIrse chan MensajeABarraIrse, canalConDisponiblesParaBajas chan MensajeADisponibles) {
	diccionario := make(map[int]int) // Mapea patentes a cuando llegaron
	var canalParaRecibirPagos chan MensajeHinchaPagar = make(chan MensajeHinchaPagar)
	for {
		select {
		case pedidoAlta := <-canalConDisponiblesParaAltas:
			diccionario[pedidoAlta.patente] = int(time.Now().Unix())
		case pedidoIrse := <-canalConHinchaParaIrse:
			pedidoIrse.canal <- MensajeAHinchaIrse{
				precio:         calcularPrecio(diccionario, pedidoIrse.patente),
				canalParaPagar: canalParaRecibirPagos,
			}
		case pago := <-canalParaRecibirPagos:
			if pago.pago >= calcularPrecio(diccionario, pago.patente) {
				delete(diccionario, pago.patente)
				pago.canalParaResponder <- true
				// Para no bloquearse
				go func(patente int, canal chan<- MensajeADisponibles) {
					canal <- MensajeADisponibles{patente: patente}
				}(pago.patente, canalConDisponiblesParaBajas)
			} else {
				pago.canalParaResponder <- false
			}
		}

	}
}

func hincha(patente int, canalConTrapitos chan MensajeHinchaLugar, canalConBarra chan MensajeABarraIrse) {
	var canalParaRecibirLugar chan int = make(chan int)
	canalConTrapitos <- MensajeHinchaLugar{patente: patente, canalRespuesta: canalParaRecibirLugar}
	<-canalParaRecibirLugar // Recibe el lugar
	verPartido()
	// Me quiero ir, asi que le comunico a la barra mi patente y le doy un canal para que me responda el precio
	pudePagar := false
	var miCanalParaPagar chan MensajeAHinchaIrse = make(chan MensajeAHinchaIrse)
	var miCanalParaVerSiMePuedoIr chan bool = make(chan bool)
	for !pudePagar {
		canalConBarra <- MensajeABarraIrse{
			patente: patente,
			canal:   miCanalParaPagar,
		}
		infoPago := <-miCanalParaPagar
		infoPago.canalParaPagar <- MensajeHinchaPagar{
			patente:            patente,
			pago:               infoPago.precio,
			canalParaResponder: miCanalParaVerSiMePuedoIr,
		}
		pudePagar = <-miCanalParaVerSiMePuedoIr
	}

}
