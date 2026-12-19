package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

func ejecutar(argumentos []string, salida, errores io.Writer) int {
	rutaEntrada := ""
	for i := 0; i < len(argumentos); i++ {
		if argumentos[i] == "--input" && i+1 < len(argumentos) {
			rutaEntrada = argumentos[i+1]
			i++
		} else if argumentos[i] == "-h" || argumentos[i] == "--help" {
			fmt.Fprintln(salida, "Uso: regresion --input estudiantes.csv")
			fmt.Fprintln(salida, "El CSV debe tener columnas: horas,nota")
			return 0
		} else {
			fmt.Fprintf(errores, "argumento desconocido: %s\n", argumentos[i])
			return 2
		}
	}

	var valores []Observacion
	if rutaEntrada == "" {
		valores = DatosEstudiantes
	} else {
		archivo, err := os.Open(rutaEntrada)
		if err != nil {
			fmt.Fprintf(errores, "no se pudo abrir el archivo: %v\n", err)
			return 1
		}
		defer archivo.Close()

		valores, err = CargarCSV(archivo)
		if err != nil {
			fmt.Fprintln(errores, err)
			return 1
		}
	}

	resultado, err := Calcular(valores)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}

	imprimirResultado(salida, resultado)
	return 0
}

func imprimirResultado(escritura io.Writer, r Resultado) {
	fmt.Fprintf(escritura, "Observaciones cargadas: n = %d\n", r.N)
	fmt.Fprintln(escritura, "Tabla de datos:")
	fmt.Fprintln(escritura, "horas\tnota")
	for _, valor := range r.Valores {
		fmt.Fprintf(escritura, "%.6g\t%.6g\n", valor.X, valor.Y)
	}

	fmt.Fprintf(escritura, "\nMedia X: %.6g\n", r.MediaX)
	fmt.Fprintf(escritura, "Media Y: %.6g\n", r.MediaY)
	fmt.Fprintf(escritura, "Σ(X-X̄)(Y-Ȳ): %.6g\n", r.Sxy)
	fmt.Fprintf(escritura, "Σ(X-X̄)²: %.6g\n", r.Sxx)
	fmt.Fprintf(escritura, "Pendiente β₁: %.6g\n", r.Beta1)
	fmt.Fprintf(escritura, "Intercepto β₀: %.6g\n", r.Beta0)
	fmt.Fprintf(escritura, "Recta: Ŷ = %.6g + %.6g·X\n", r.Beta0, r.Beta1)

	fmt.Fprintln(escritura, "\nPredicciones y errores:")
	fmt.Fprintln(escritura, "X\tY real\tŶ\terror\terror²")
	var sumaErrores float64
	for i, valor := range r.Valores {
		fmt.Fprintf(escritura, "%.6g\t%.6g\t%.6g\t%.6g\t%.6g\n",
			valor.X, valor.Y, r.Predicciones[i], r.Errores[i], r.ErroresCuadrados[i])
		sumaErrores += r.Errores[i]
	}
	if math.Abs(sumaErrores) < 1e-12 {
		fmt.Fprintln(escritura, "Suma de errores: 0")
	} else {
		fmt.Fprintf(escritura, "Suma de errores: %.6g\n", sumaErrores)
	}

	fmt.Fprintf(escritura, "SCE: %.6g\n", r.SCE)
	fmt.Fprintf(escritura, "SCT: %.6g\n", r.SCT)
	fmt.Fprintf(escritura, "MSE: %.6g\n", r.MSE)
	if r.R2Valido {
		fmt.Fprintf(escritura, "R²: %.6g\n", r.R2)
		fmt.Fprintf(escritura, "Interpretación: el modelo explica %.1f%% de la variación de las notas; el %.1f%% restante se debe a otros factores.\n",
			r.R2*100, (1-r.R2)*100)
	} else {
		fmt.Fprintln(escritura, ErrSCTCero)
	}
}
