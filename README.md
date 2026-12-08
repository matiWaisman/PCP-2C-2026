# PCP — Programación Concurrente y Paralela (2C 2026)

Material de la materia: resoluciones de las prácticas, laboratorios, simulacros de parcial y el machete del segundo parcial.

> Repositorio con ejercicios de las guías que resolví mientras cursaba la materia el segundo cuatrimestre del 2026, puede haber algún ejercicio que esté mal. No es un reemplazo a las clases ni a las consultas en clase. Si encontrás algo que no te gusta podés abrir un PR ;).

## Contenido

### `practicas/`

| Carpeta | Tema |
|---|---|
| [`01-mutex`](practicas/01-mutex) | Exclusión mutua |
| [`02-semaforos`](practicas/02-semaforos) | Semáforos |
| [`03-monitores`](practicas/03-monitores) | Monitores |
| [`04-lock-free`](practicas/04-lock-free) | Estructuras lock-free |
| [`05-stm`](practicas/05-stm) | Memoria transaccional (STM) en Haskell |
| [`06-pasaje-de-mensajes`](practicas/06-pasaje-de-mensajes) | Pasaje de mensajes en Go |
| [`07-logica-temporal`](practicas/07-logica-temporal) | Lógica temporal y LTS |
| [`08-paralelismo`](practicas/08-paralelismo) | Paralelismo de tareas |

Cada carpeta tiene las diapositivas de la clase (PDF) y las resoluciones de la guía.

### `labos/`

| Carpeta | Tema | Lenguaje |
|---|---|---|
| [`semaforos`](labos/semaforos) | Laboratorio de semáforos | Java |
| [`estructuras-lockfree`](labos/estructuras-lockfree) | Laboratorio de estructuras concurrentes (sets sobre listas) | Java + Maven |
| [`go`](labos/go) | Laboratorio de Go (goroutines y canales) | Go |

### `simulacros/`

- [`1P`](simulacros/1P): simulacro del primer parcial.
- [`2P`](simulacros/2P): simulacro del segundo parcial, con soluciones.

### `machete-2P/`

Machete del segundo parcial (guías 5 a 8), hecho en [Typst](https://typst.app). Ver [`machete-2P/README.md`](machete-2P/README.md).

## Requisitos

- **Java** (JDK 21 o superior) para las prácticas 1 a 4 y 8, y los labos de semáforos y estructuras lock-free.
- **GHC** para las prácticas en Haskell (STM).
- **Go** para las prácticas de pasaje de mensajes y el labo de Go.
- **Typst**, solo si querés recompilar el machete.
