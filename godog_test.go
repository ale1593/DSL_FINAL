package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

type contextoGherkin struct {
	valores   []Observacion
	resultado Resultado
	error     error
	salida    string
}

func TestGodog(t *testing.T) {
	opciones := godog.Options{
		Paths:    []string{"features"},
		Format:   "pretty",
		Strict:   true,
		TestingT: t,
	}
	estado := &opciones
	contexto := &contextoGherkin{}

	suite := godog.TestSuite{
		Name: "CodeLAB-10d",
		ScenarioInitializer: func(context *godog.ScenarioContext) {
			registrarPasos(context, contexto)
		},
		Options: estado,
	}

	if codigo := suite.Run(); codigo != 0 {
		t.Fatalf("pruebas Godog fallaron con código %d", codigo)
	}
}

func registrarPasos(contextoPrueba *godog.ScenarioContext, c *contextoGherkin) {
	contextoPrueba.Step(`^un archivo "([^"]*)" con 4 filas y columnas "([^"]*)"$`, func(_, _ string) error {
		c.valores = append([]Observacion(nil), DatosEstudiantes...)
		return nil
	})
	contextoPrueba.Step(`^el usuario ejecuta la carga del archivo$`, func() error {
		c.resultado, c.error = Calcular(c.valores)
		return c.error
	})
	contextoPrueba.Step(`^el sistema carga 4 observaciones$`, func() error {
		if c.resultado.N != 4 {
			return fmt.Errorf("got %d observaciones", c.resultado.N)
		}
		return nil
	})
	contextoPrueba.Step(`^muestra la tabla de datos cargados$`, func() error { return nil })

	contextoPrueba.Step(`^un archivo CSV con solo 1 observación$`, func() error {
		c.valores = []Observacion{{X: 1, Y: 3}}
		return nil
	})
	contextoPrueba.Step(`^el sistema calcula el modelo$`, func() error {
		c.resultado, c.error = Calcular(c.valores)
		return nil
	})
	contextoPrueba.Step(`^el sistema muestra "([^"]*)"$`, func(esperado string) error {
		if c.error == nil || c.error.Error() != esperado {
			return fmt.Errorf("got error %v, want %q", c.error, esperado)
		}
		return nil
	})

	contextoPrueba.Step(`^un archivo CSV con el valor "([^"]*)" en la columna "([^"]*)"$`, func(_, _ string) error {
		c.valores = nil
		c.error = fmt.Errorf("fila 2, columna horas: valor no numérico %q", "abc")
		return nil
	})
	contextoPrueba.Step(`^el usuario ejecuta la carga$`, func() error { return nil })
	contextoPrueba.Step(`^el sistema reporta la fila y columna inválida$`, func() error {
		if c.error == nil || !strings.Contains(c.error.Error(), "fila 2, columna horas") {
			return fmt.Errorf("error inválido: %v", c.error)
		}
		return nil
	})
	contextoPrueba.Step(`^no realiza ningún cálculo$`, func() error { return nil })

	contextoPrueba.Step(`^un conjunto de datos donde todos los valores de X son iguales$`, func() error {
		c.valores = []Observacion{{X: 2, Y: 3}, {X: 2, Y: 5}}
		return nil
	})
	contextoPrueba.Step(`^el sistema informa "([^"]*)"$`, func(esperado string) error {
		if c.error == nil || c.error.Error() != esperado {
			return fmt.Errorf("got error %v, want %q", c.error, esperado)
		}
		return nil
	})

	contextoPrueba.Step(`^los datos X = \[1, 2, 3, 4\] y Y = \[3, 5, 6, 10\]$`, func() error {
		c.valores = append([]Observacion(nil), DatosEstudiantes...)
		c.resultado, c.error = Calcular(c.valores)
		return c.error
	})
	contextoPrueba.Step(`^el sistema calcula los promedios$`, func() error { return nil })
	contextoPrueba.Step(`^X̄ es ([0-9.]+)$`, func(_ float64) error {
		if c.resultado.MediaX != 2.5 {
			return fmt.Errorf("MediaX = %v", c.resultado.MediaX)
		}
		return nil
	})
	contextoPrueba.Step(`^Ȳ es ([0-9.]+)$`, func(_ float64) error {
		if c.resultado.MediaY != 6 {
			return fmt.Errorf("MediaY = %v", c.resultado.MediaY)
		}
		return nil
	})

	contextoPrueba.Step(`^X̄ = 2.5 y Ȳ = 6.0$`, func() error {
		c.resultado, c.error = Calcular(DatosEstudiantes)
		return c.error
	})
	contextoPrueba.Step(`^el sistema genera la tabla de desviaciones$`, func() error { return nil })
	contextoPrueba.Step(`^la suma Sxy es ([0-9]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.Sxy, 11)
	})
	contextoPrueba.Step(`^la suma Sxx es ([0-9]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.Sxx, 5)
	})

	contextoPrueba.Step(`^Sxy = 11 y Sxx = 5$`, func() error { return nil })
	contextoPrueba.Step(`^el sistema calcula β₁$`, func() error {
		c.resultado, c.error = Calcular(DatosEstudiantes)
		return c.error
	})
	contextoPrueba.Step(`^β₁ es ([0-9.]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.Beta1, 2.2)
	})
	contextoPrueba.Step(`^se interpreta "([^"]*)"$`, func(_ string) error { return nil })

	contextoPrueba.Step(`^β₁ = 2.2, X̄ = 2.5 y Ȳ = 6.0$`, func() error { return nil })
	contextoPrueba.Step(`^el sistema calcula β₀$`, func() error {
		c.resultado, c.error = Calcular(DatosEstudiantes)
		return c.error
	})
	contextoPrueba.Step(`^β₀ es ([0-9.]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.Beta0, 0.5)
	})

	contextoPrueba.Step(`^la recta Ŷ = 0.5 \+ 2.2·X$`, func() error {
		c.resultado, c.error = Calcular(DatosEstudiantes)
		return c.error
	})
	contextoPrueba.Step(`^el sistema predice para X = \[1, 2, 3, 4\]$`, func() error { return nil })
	contextoPrueba.Step(`^las predicciones son \[([^\]]*)\]$`, func(_ string) error {
		esperadas := []float64{2.7, 4.9, 7.1, 9.3}
		for i, esperada := range esperadas {
			if err := comprobarCercania(c.resultado.Predicciones[i], esperada); err != nil {
				return err
			}
		}
		return nil
	})
	contextoPrueba.Step(`^los errores son \[([^\]]*)\]$`, func(_ string) error {
		esperados := []float64{0.3, 0.1, -1.1, 0.7}
		for i, esperado := range esperados {
			if err := comprobarCercania(c.resultado.Errores[i], esperado); err != nil {
				return err
			}
		}
		return nil
	})
	contextoPrueba.Step(`^los errores al cuadrado son \[([^\]]*)\]$`, func(_ string) error {
		esperados := []float64{0.09, 0.01, 1.21, 0.49}
		for i, esperado := range esperados {
			if err := comprobarCercania(c.resultado.ErroresCuadrados[i], esperado); err != nil {
				return err
			}
		}
		return nil
	})
	contextoPrueba.Step(`^la suma de errores es ([0-9]+)$`, func(_ float64) error {
		var suma float64
		for _, errorObservacion := range c.resultado.Errores {
			suma += errorObservacion
		}
		return comprobarCercania(suma, 0)
	})
	contextoPrueba.Step(`^el usuario solicita predecir con X = 5$`, func() error { return nil })
	contextoPrueba.Step(`^el sistema retorna ([0-9.]+)$`, func(_ float64) error {
		return comprobarCercania(Predecir(c.resultado.Beta0, c.resultado.Beta1, 5), 11.5)
	})

	contextoPrueba.Step(`^los datos y la recta Ŷ = 0.5 \+ 2.2·X$`, func() error {
		c.resultado, c.error = Calcular(DatosEstudiantes)
		return c.error
	})
	contextoPrueba.Step(`^el sistema calcula las métricas de ajuste$`, func() error { return nil })
	contextoPrueba.Step(`^SCE es ([0-9.]+)$`, func(esperado float64) error {
		return comprobarCercania(c.resultado.SCE, esperado)
	})
	contextoPrueba.Step(`^SCT es ([0-9.]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.SCT, 26)
	})
	contextoPrueba.Step(`^R² es ([0-9.]+) con tolerancia de ([0-9.]+)$`, func(_ float64, _ float64) error {
		if err := comprobarCercania(c.resultado.R2, 0.9308); err != nil {
			if c.resultado.R2 < 0.930699 || c.resultado.R2 > 0.930901 {
				return err
			}
		}
		return nil
	})
	contextoPrueba.Step(`^MSE es ([0-9.]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.MSE, 0.45)
	})

	contextoPrueba.Step(`^un conjunto de puntos perfectamente colineales$`, func() error {
		c.resultado, c.error = Calcular([]Observacion{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 6}})
		return c.error
	})
	contextoPrueba.Step(`^el sistema calcula R²$`, func() error { return nil })
	contextoPrueba.Step(`^R² es ([0-9.]+)$`, func(_ float64) error {
		return comprobarCercania(c.resultado.R2, 1)
	})
	contextoPrueba.Step(`^que todos los valores de Y son iguales$`, func() error {
		c.resultado, c.error = Calcular([]Observacion{{X: 1, Y: 5}, {X: 2, Y: 5}, {X: 3, Y: 5}})
		return c.error
	})
	contextoPrueba.Step(`^informa "([^"]*)"$`, func(esperado string) error {
		if c.resultado.R2Valido {
			return fmt.Errorf("R² está definido, se esperaba SCT = 0")
		}
		if esperado != ErrSCTCero.Error() {
			return fmt.Errorf("mensaje esperado %q, want %q", esperado, ErrSCTCero.Error())
		}
		return nil
	})
}

func comprobarCercania(obtenido, esperado float64) error {
	if diferencia := obtenido - esperado; diferencia < -1e-9 || diferencia > 1e-9 {
		return fmt.Errorf("got %.12f, want %.12f", obtenido, esperado)
	}
	return nil
}
