# Gestor de dependencias

Go incluye su propio gestor de dependencias, los módulos (`go mod`), desde la versión 1.11, y desde la versión 1.16 es el modo que se usa por defecto.

# Elección del gestor de tareas

## Criterios

Antes de buscar herramientas, he fijado los criterios para elegir el gestor de tareas.

El primero son los estándares del lenguaje. Go no define ningún gestor de tareas estándar; lo que sí es estándar son las órdenes de su propia herramienta (`go build`, `go test`, `gofmt`...), así que cualquier gestor de tareas se limitará a lanzar esas órdenes.

A partir de ahí, solo tengo en cuenta criterios que afectan al proyecto y que se pueden medir:

- Tiempo de ejecución de las tareas: las tareas se van a ejecutar continuamente, tanto durante el desarrollo como en la integración continua, así que interesa que el gestor tarde lo menos posible en ejecutarlas.
- Tiempo de instalación en un entorno limpio: a partir de los objetivos 5 y 6 el proyecto se ejecutará en contenedores y en integración continua, donde la herramienta tendrá que estar disponible cada vez que se cree el entorno.
- Mantenimiento: una herramienta que no se mantiene aumenta la deuda técnica, porque más adelante habría que sustituirla.

## Alternativas consideradas

A partir de estos criterios, he elegido herramientas que siguen enfoques distintos para definir las tareas:

- GNU Make: las tareas se definen en un `Makefile`.
- Robo: las tareas se definen en un fichero YAML (`robo.yml`).
- xc: las tareas se definen en bloques de código dentro de un fichero Markdown.
- goyek: las tareas se definen como código Go dentro del propio proyecto.

## Mediciones

En todas las herramientas se define una tarea `check` que ejecuta la misma orden:

`gofmt -e . > /dev/null`

`gofmt -e` analiza la sintaxis de todos los ficheros `.go` del proyecto sin compilarlos, y termina con error si encuentra alguno. Su salida normal (el código formateado) se descarta, porque solo interesa saber si hay errores de sintaxis.

- Tiempo de ejecución: `hyperfine -N` (sin shell, porque las órdenes tardan menos de 5 ms) con 50 ejecuciones de la tarea `check` de cada herramienta, más 5 previas que no se cuentan (`--warmup 5`). También se mide `gofmt -e .` directamente, como referencia del tiempo mínimo posible.
- Instalación: `hyperfine` con 5 ejecuciones, cada una en un contenedor nuevo de la imagen `golang:1.27.2` (la versión de `go.mod`), comparando con un contenedor que no hace nada para descontar lo que tarda en arrancar. En algunas de estas medidas hyperfine avisa de valores atípicos, debidos a la red y a las cachés del sistema, pero la diferencia entre herramientas es de segundos, mucho mayor que esa variación.
- Mantenimiento: fecha de la última versión y del último commit en el repositorio de cada herramienta.

Las pruebas se hacen en una copia del repositorio, para no añadir al proyecto ficheros de herramientas que no se van a usar.

## Resultados de las mediciones

### GNU Make

- Tiempo de ejecución: `make check` tarda 11,4 ms ± 0,6 ms. Como referencia, `gofmt -e .` directo tarda 7,3 ms ± 0,6 ms.
- Instalación: ninguna. Make 4.4.1 ya viene incluido en la imagen `golang:1.27.2`, y un contenedor que ejecuta `make --version` tarda lo mismo que uno vacío (369,3 ms ± 50,8 ms frente a 404,2 ms ± 15,5 ms).
- Mantenimiento: la última versión es la 4.4.1, publicada el 26 de febrero de 2023 ([GNU Make](https://www.gnu.org/software/make/)).

![Tiempo de ejecución de GNU Make](../img/automatizacion/make.png)

![Instalación de GNU Make](../img/automatizacion/make-instalacion.png)

### Robo

- Tiempo de ejecución: `robo check` tarda 14,3 ms ± 0,7 ms. Como referencia, `gofmt -e .` directo tarda 7,4 ms ± 0,4 ms.
- Instalación: 6,05 s ± 0,63 s en un contenedor nuevo, frente a 0,45 s de un contenedor vacío, es decir, unos 5,6 s de instalación.
- Mantenimiento: el último commit y la última versión (v0.8.0) son del 19 de octubre de 2022, y no ha tenido cambios desde entonces ([repositorio](https://github.com/tj/robo)).

![Tiempo de ejecucion de Robo](../img/automatizacion/robo.png)

![Instalación de Robo](../img/automatizacion/robo-instalacion.png)

### xc

- Tiempo de ejecución: `xc check` tarda 12,8 ms ± 0,8 ms. Como referencia, `gofmt -e .` directo tarda 7,2 ms ± 0,4 ms.
- Instalación: 6,88 s ± 0,99 s en un contenedor nuevo, frente a 0,42 s de un contenedor vacío, es decir, unos 6,5 s de instalación.
- Mantenimiento: la última versión es la v0.9.0, del 5 de enero de 2026, y el último commit es del 18 de septiembre de 2026 ([repositorio](https://github.com/joerdav/xc)).

![Tiempo de ejecución de xc](../img/automatizacion/xc.png)

![Instalación de xc](../img/automatizacion/xc-instalacion.png)

### goyek

- Tiempo de ejecución: `go run ./build check` tarda 63,3 ms ± 14,9 ms, porque `go run` tiene que comprobar y preparar el programa de tareas antes de ejecutarlo. Como referencia, `gofmt -e .` directo tarda 7,3 ms ± 0,5 ms.
- Instalación: 3,60 s ± 0,14 s en descargar goyek y compilar el programa de tareas en un contenedor nuevo, frente a 0,43 s de un contenedor vacío, es decir, unos 3,2 s.
- Mantenimiento: la última versión es la v3.0.1, del 9 de diciembre de 2025, y el último commit es del 9 de septiembre de 2026 ([repositorio](https://github.com/goyek/goyek)).

![Tiempo de ejecucion de goyek](../img/automatizacion/goyek.png)

![Instalación de goyek](../img/automatizacion/goyek-instalacion.png)

## Elección final

Después de realizar todas las mediciones, he elegido GNU Make como gestor de tareas para AeroPlan:

- Tiempo de ejecución: `make check` es la más rápida, con 11,4 ms, frente a 12,8 ms de xc, 14,3 ms de Robo y 63,3 ms de goyek. La diferencia con xc y Robo es pequeña, pero goyek tarda más de cinco veces más.
- Instalación: no hay que instalarlo, porque ya viene en la imagen oficial de Go, mientras que goyek, Robo y xc añaden unos 3,2 s, 5,6 s y 6,5 s cada vez que se crea un entorno nuevo.
- Mantenimiento: su última versión es de febrero de 2023, más antigua que las de xc y goyek, así que en este criterio no es la mejor opción. Robo, en cambio, no tiene cambios desde octubre de 2022, lo que aumentaría la deuda técnica del proyecto.

Make es la mejor opción en dos de los tres criterios, y precisamente en los dos que afectan a cada ejecución del proyecto, tanto en desarrollo como en contenedores e integración continua.