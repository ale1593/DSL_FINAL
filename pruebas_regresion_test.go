package main

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestCalcularConjuntoReferencia(t *testing.T) {
	resultado, err := Calcular(DatosEstudiantes)
	if err != nil {
		t.Fatal(err)
	}

	assertNear(t, "MediaX", resultado.MediaX, 2.5)
	assertNear(t, "MediaY", resultado.MediaY, 6)
	assertNear(t, "beta0", resultado.Beta0, 0.5)
	assertNear(t, "beta1", resultado.Beta1, 2.2)
	assertNear(t, "SCE", resultado.SCE, 1.80)
	assertNear(t, "SCT", resultado.SCT, 26)
	assertNear(t, "MSE", resultado.MSE, 0.45)
	assertNear(t, "R2", resultado.R2, 0.930769230769)

	prediccionesEsperadas := []float64{2.7, 4.9, 7.1, 9.3}
	erroresEsperados := []float64{0.3, 0.1, -1.1, 0.7}
	for i := range DatosEstudiantes {
		assertNear(t, "prediccion", resultado.Predicciones[i], prediccionesEsperadas[i])
		assertNear(t, "error", resultado.Errores[i], erroresEsperados[i])
	}
}

func TestCargarCSV(t *testing.T) {
	valores, err := CargarCSV(strings.NewReader("horas,nota\n1,3\n2,5\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(valores) != 2 {
		t.Fatalf("got %d observations, want 2", len(valores))
	}
}

func TestCargarCSVRechazaValorNoNumerico(t *testing.T) {
	_, err := CargarCSV(strings.NewReader("horas,nota\nabc,3\n"))
	if err == nil || !strings.Contains(err.Error(), "fila 2, columna horas") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCalcularRechazaDatosInsuficientes(t *testing.T) {
	_, err := Calcular([]Observacion{{X: 1, Y: 3}})
	if !errors.Is(err, ErrDatosInsuficientes) {
		t.Fatalf("got %v, want ErrDatosInsuficientes", err)
	}
}

func TestCalcularRechazaVarianzaXCero(t *testing.T) {
	_, err := Calcular([]Observacion{{X: 2, Y: 3}, {X: 2, Y: 5}})
	if !errors.Is(err, ErrVarianzaXCero) {
		t.Fatalf("got %v, want ErrVarianzaXCero", err)
	}
}

func TestYConstante(t *testing.T) {
	resultado, err := Calcular([]Observacion{{X: 1, Y: 5}, {X: 2, Y: 5}, {X: 3, Y: 5}})
	if err != nil {
		t.Fatal(err)
	}
	if resultado.R2Valido {
		t.Fatal("R2 should be undefined")
	}
}

func TestAjustePerfecto(t *testing.T) {
	resultado, err := Calcular([]Observacion{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 6}})
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "R2", resultado.R2, 1)
	assertNear(t, "SSE", resultado.SCE, 0)
}

func TestPredecir(t *testing.T) {
	assertNear(t, "prediction", Predecir(0.5, 2.2, 5), 11.5)
}

func TestEjecutarConCSV(t *testing.T) {
	var salida, errores bytes.Buffer
	codigo := ejecutar([]string{"--input", "estudiantes.csv"}, &salida, &errores)
	if codigo != 0 {
		t.Fatalf("exit code %d: %s", codigo, errores.String())
	}
	texto := salida.String()
	for _, esperado := range []string{"n = 4", "Pendiente β₁: 2.2", "Intercepto β₀: 0.5", "SCE: 1.8", "SCT: 26", "R²: 0.930769", "MSE: 0.45"} {
		if !strings.Contains(texto, esperado) {
			t.Errorf("output missing %q:\n%s", esperado, texto)
		}
	}
}

func assertNear(t *testing.T, nombre string, obtenido, esperado float64) {
	t.Helper()
	if math.Abs(obtenido-esperado) >= 1e-9 {
		t.Errorf("%s = %.12f, want %.12f", nombre, obtenido, esperado)
	}
}
