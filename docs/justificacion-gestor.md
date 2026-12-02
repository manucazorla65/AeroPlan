# Gestor de dependencias

Go incluye su propio gestor de dependencias, los módulos (`go mod`), desde la versión 1.11, y desde la versión 1.16 es el modo que se usa por defecto.

# Elección del gestor de tareas

## Criterios

Antes de buscar herramientas, he fijado los criterios para elegir el gestor de tareas.

El primero son los estándares del lenguaje. Go no define ningún gestor de tareas estándar; lo que sí es estándar son las órdenes de su propia herramienta (`go build`, `go test`, `gofmt`...), así que cualquier gestor de tareas se limitará a lanzar esas órdenes.

A partir de ahí, solo tengo en cuenta criterios que afectan al proyecto y que se pueden medir:

- Sobrecarga al ejecutar las tareas: las tareas se van a ejecutar continuamente, tanto durante el desarrollo como en la integración continua, así que el gestor no debe añadir tiempo a las órdenes que lanza.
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

- Sobrecarga: `hyperfine -N` (sin shell, porque las órdenes tardan menos de 5 ms) con 5 ejecuciones de calentamiento y 50 ejecuciones, comparando cada herramienta con la ejecución directa de `gofmt -e .`.
- Instalación: `hyperfine` con 5 ejecuciones, cada una en un contenedor nuevo de la imagen `golang:1.27.2` (la versión de `go.mod`), comparando con un contenedor que no hace nada para descontar lo que tarda en arrancar. En algunas de estas medidas hyperfine avisa de valores atípicos, debidos a la red y a las cachés del sistema, pero la diferencia entre herramientas es de segundos, mucho mayor que esa variación.
- Mantenimiento: fecha de la última versión y del último commit en el repositorio de cada herramienta.

Las pruebas se hacen en una copia del repositorio, para no añadir al proyecto ficheros de herramientas que no se van a usar.