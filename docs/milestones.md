# Milestones

## Milestone 0: Análisis inicial

En el milestone 0 se trabaja únicamente sobre el problema de la historia de usuario HU001, usando la metodología DDD.

El milestone será válido si se aplica la metodología DDD.

## Milestone 1: Lógica y pruebas

En el milestone 1 se sigue trabajando sobre el problema de la HU001, incorporando la lógica de negocio sobre el modelo obtenido en el milestone anterior y tests que la comprueben.

Como producto mínimamente viable, el proyecto dispondrá de herramientas que permitan automatizar la instalación de dependencias, la comprobación de la sintaxis de los fuentes y la ejecución de los tests, y de un plan de vuelo que, a partir de las zonas UAS de ENAIRE, indique a un piloto si puede volar en la localización de un encargo, hasta qué altura y si necesita permiso según su licencia.

El milestone será válido cuando `make test` pase, con datos reales de ENAIRE, estos tests relacionados con issues de la HU001:

- `TestCondicionesDeUnEncargo`: las condiciones de vuelo de encargos reales según la licencia.
- `TestEncargoConLicenciaDesconocida` y `TestEncargoEnUnaLocalizacionImposible`: se rechazan una licencia que no existe y unas coordenadas imposibles.
- `TestPlanDeVueloConZonasReales`, `TestPlanDeVueloSinZonasRepetidas` y `TestPlanDeVueloSinZonas`: el plan de vuelo se construye con las zonas de ENAIRE, sin repetirlas y nunca vacío.
- `TestRestriccionMasRestrictivaEnUnaLocalizacion` y `TestRestriccionMasRestrictiva`: cuando las zonas se solapan se aplica la más restrictiva.
- `TestZonaContieneLocalizacion`, `TestZonaSinArea` y `TestHuecoSinArea`: una localización está en una zona si está dentro de su contorno y fuera de sus huecos.
- `TestAlturaLibre` y `TestRestriccionConAlturasImposibles`: hasta qué altura se puede volar en cada franja de ENAIRE.
- `TestTipoRestriccionDeENAIRE`, `TestTipoRestriccionDesconocido`, `TestCategoriaDeLaLicencia` y `TestLicenciaDesconocida`: los tipos de restricción y las categorías de las licencias.