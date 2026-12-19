# Regresión lineal simple en Go

Aplicación de línea de comandos para calcular una regresión lineal simple por Mínimos Cuadrados Ordinarios (MCO). El proyecto incluye pruebas unitarias y escenarios Gherkin ejecutados con Godog.

## Requisitos previos

- Git, para clonar el repositorio.
- Go 1.22 o superior, según la directiva del módulo en `go.mod`.
- Conexión a Internet para descargar Godog y las dependencias del módulo.
- Windows PowerShell para los comandos principales de esta guía. También se incluyen equivalencias para Linux y macOS.

Comprueba las herramientas instaladas:

```powershell
git --version
go version
```

Godog v0.16.0 ya está declarado como dependencia del proyecto. No se necesita instalar un ejecutable Godog por separado.

## 1. Clonar el repositorio

Abre PowerShell en el directorio donde quieras guardar el proyecto y ejecuta:

```powershell
git clone https://github.com/ale1593/DSL_FINAL.git
cd DSL_FINAL
```

Confirma que estás en la raíz del proyecto:

```powershell
Get-Location
Get-ChildItem
```

En esa carpeta deben estar `go.mod`, `principal.go`, `estudiantes.csv` y la carpeta `features`.

## 2. Descargar las dependencias

Desde la raíz del proyecto, ejecuta:

```powershell
go mod download
```

Go descargará Godog y las demás dependencias declaradas por el módulo.

## 3. Compilar en Windows

Genera el ejecutable en la carpeta actual:

```powershell
go build -o regresion.exe .
```

Si la compilación termina sin errores, el archivo `regresion.exe` estará en la raíz del proyecto.

## 4. Ejecutar el programa

Ejecuta el programa compilado con el CSV incluido en el repositorio:

```powershell
.\regresion.exe --input estudiantes.csv
```

El CSV requiere las columnas `horas,nota`. Para el dataset del proyecto, la salida incluye:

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

R² se imprime con seis decimales (`0.930769`), que redondeado a cuatro decimales es `0.9308`. SCE aparece como `1.8`, equivalente a `1.80`. La salida también incluye las predicciones y errores para las observaciones de entrenamiento.

La aplicación de línea de comandos no acepta actualmente un argumento para solicitar una predicción nueva en X = 5. Ese caso se verifica mediante las pruebas unitarias y Gherkin.

## 5. Ejecutar las pruebas unitarias y Gherkin

Para ejecutar todas las pruebas del módulo:

```powershell
go test ./...
```

Este comando ejecuta las pruebas unitarias de `pruebas_regresion_test.go` y la suite Godog de `godog_test.go`. Si todo pasa, Go informa `ok`; si una prueba falla, informa `FAIL` y devuelve un código de salida distinto de cero.

## 6. Ejecutar específicamente Godog

Para ejecutar los escenarios Gherkin con salida detallada:

```powershell
go test -run TestGodog -v
```

La suite busca los escenarios en `features` y ejecuta estos cinco archivos:

- `features/carga_datos.feature`
- `features/promedios_desviaciones.feature`
- `features/estimacion_parametros.feature`
- `features/predicciones_errores.feature`
- `features/coeficiente_determinacion.feature`

Cuando los escenarios pasan, la salida muestra el resumen de escenarios y pasos aprobados. La suite está configurada en modo estricto; los pasos fallidos, indefinidos o pendientes hacen que la prueba falle.

## Linux y macOS

Los mismos comandos de clonación, dependencias y pruebas funcionan en una terminal Bash:

```bash
git clone https://github.com/ale1593/DSL_FINAL.git
cd DSL_FINAL
go mod download
```

Para compilar y ejecutar en Linux o macOS, usa un nombre de ejecutable sin la extensión `.exe`:

```bash
go build -o regresion .
./regresion --input estudiantes.csv
```

Las pruebas son iguales:

```bash
go test ./...
go test -run TestGodog -v
```

## Resultados de referencia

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
