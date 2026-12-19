package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

var (
	ErrDatosInsuficientes = errors.New("se requieren al menos 2 observaciones")
	ErrVarianzaXCero      = errors.New("Σ(X-X̄)² = 0, no se puede calcular la pendiente")
	ErrSCTCero            = errors.New("R² no definido (SCT = 0)")
)

type Observacion struct {
	X float64
	Y float64
}

var DatosEstudiantes = []Observacion{
	{X: 1, Y: 3},
	{X: 2, Y: 5},
	{X: 3, Y: 6},
	{X: 4, Y: 10},
}

func CargarCSV(lector io.Reader) ([]Observacion, error) {
	lectorCSV := csv.NewReader(lector)
	lectorCSV.TrimLeadingSpace = true

	encabezado, err := lectorCSV.Read()
	if err != nil {
		return nil, fmt.Errorf("error leyendo el encabezado: %w", err)
	}
	if len(encabezado) < 2 {
		return nil, errors.New("el CSV debe contener las columnas \"horas,nota\"")
	}

	columnaHoras := -1
	columnaNota := -1
	for i, nombre := range encabezado {
		switch strings.ToLower(strings.TrimSpace(nombre)) {
		case "horas":
			columnaHoras = i
		case "nota":
			columnaNota = i
		}
	}
	if columnaHoras < 0 || columnaNota < 0 {
		return nil, errors.New("el CSV debe contener las columnas \"horas,nota\"")
	}

	var observaciones []Observacion
	numeroFila := 1
	for {
		fila, err := lectorCSV.Read()
		if err == io.EOF {
			break
		}
		numeroFila++
		if err != nil {
			return nil, fmt.Errorf("fila %d: CSV inválido: %w", numeroFila, err)
		}
		if columnaHoras >= len(fila) || columnaNota >= len(fila) {
			return nil, fmt.Errorf("fila %d: faltan columnas", numeroFila)
		}

		x, err := strconv.ParseFloat(strings.TrimSpace(fila[columnaHoras]), 64)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, fmt.Errorf("fila %d, columna horas: valor no numérico %q", numeroFila, fila[columnaHoras])
		}
		y, err := strconv.ParseFloat(strings.TrimSpace(fila[columnaNota]), 64)
		if err != nil || math.IsNaN(y) || math.IsInf(y, 0) {
			return nil, fmt.Errorf("fila %d, columna nota: valor no numérico %q", numeroFila, fila[columnaNota])
		}
		observaciones = append(observaciones, Observacion{X: x, Y: y})
	}

	return observaciones, nil
}
