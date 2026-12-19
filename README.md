# Regresión lineal simple en Go

Aplicación de línea de comandos para calcular una regresión lineal simple por Mínimos Cuadrados Ordinarios (MCO), junto con pruebas unitarias y escenarios Gherkin ejecutados con Godog.

## Requisitos previos

- Windows y PowerShell.
- Go 1.22 o superior. La versión mínima del módulo está declarada en `go.mod`.
- Conexión a Internet la primera vez que se descarguen las dependencias.

Comprueba que Go está instalado:

```powershell
go version
```

El proyecto declara Godog v0.16.0 en `go.mod`; no es necesario instalar un ejecutable Godog por separado.

## Abrir la terminal en la raíz del proyecto

En Visual Studio Code, abre la carpeta `DSL_FINAL` y abre la terminal integrada con **Ctrl+`**. Selecciona PowerShell y cambia a la carpeta raíz:

```powershell
Set-Location 'C:\Users\ISABEL\Desktop\DSL_FINAL'
Get-Location
```

La carpeta actual debe contener `go.mod`, `principal.go` y `estudiantes.csv`. Puedes comprobarlo con:

```powershell
Get-ChildItem
```

## Descargar dependencias

Desde la raíz del proyecto, descarga Godog y las dependencias declaradas por el módulo:

```powershell
go mod download
```

## Compilar en Windows

En la raíz del proyecto, compila el programa como `regresion.exe`:

```powershell
go build -o regresion.exe .
```

Si la compilación termina correctamente, PowerShell vuelve al prompt sin mostrar errores y el ejecutable queda en la carpeta raíz. `regresion.exe` es un archivo generado, no código fuente.

## Ejecutar el programa compilado

Ejecuta el programa usando el CSV de ejemplo:

```powershell
.\regresion.exe --input estudiantes.csv
```

El archivo debe tener los encabezados `horas,nota`. Para el dataset del proyecto, la salida incluye:

```text
Observaciones cargadas: n = 4
Media X: 2.5
Media Y: 6
Pendiente β₁: 2.2
Intercepto β₀: 0.5
Recta: Ŷ = 0.5 + 2.2·X
SCE: 1.8
SCT: 26
MSE: 0.45
R²: 0.930769
```

R² se muestra con seis cifras decimales; `0.930769` redondeado a cuatro decimales es `0.9308`. SCE aparece como `1.8`, equivalente a `1.80`. También se muestran la tabla de predicciones y errores para las cuatro observaciones de entrenamiento.

La CLI actual no tiene una opción para pedir una predicción nueva como X = 5. Ese valor está comprobado por `TestPredecir` y por un escenario Godog; no forma parte de la salida de este comando.

## Ejecutar pruebas unitarias y Gherkin

Ejecuta todas las pruebas de Go del proyecto:

```powershell
go test ./...
```

Esto incluye las pruebas unitarias definidas en `pruebas_regresion_test.go` y la prueba Godog definida en `godog_test.go`, que carga los escenarios de `features`.

Si las pruebas pasan, Go muestra `ok` para el módulo y termina sin error. Si alguna falla, aparecerán mensajes `FAIL` y el comando terminará con código distinto de cero.

## Ejecutar específicamente las pruebas Godog

Ejecuta la integración BDD de forma explícita y con salida detallada:

```powershell
go test -run TestGodog -v
```

La suite está configurada para cargar `features` y ejecutar los cinco archivos:

- `features/carga_datos.feature`
- `features/promedios_desviaciones.feature`
- `features/estimacion_parametros.feature`
- `features/predicciones_errores.feature`
- `features/coeficiente_determinacion.feature`

Godog muestra los escenarios y pasos; la confirmación final indica cuántos pasaron. Un escenario o paso marcado como fallido, indefinido o pendiente requiere atención. La suite usa modo estricto, por lo que pasos indefinidos o pendientes hacen fallar la prueba.

## Resultados matemáticos de referencia

Para `X = [1, 2, 3, 4]` y `Y = [3, 5, 6, 10]`, las pruebas verifican:

| Métrica | Valor |
|---|---:|
| Promedio X | 2.5 |
| Promedio Y | 6 |
| Pendiente β₁ | 2.2 |
| Intercepto β₀ | 0.5 |
| Ecuación | Ŷ = 0.5 + 2.2X |
| SCE | 1.80 |
| MSE | 0.45 |
| SCT | 26 |
| R² | 0.9308 (redondeado) |
| Predicción para X = 5 | 11.5 |
