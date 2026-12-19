package main

type Resultado struct {
	N                int
	MediaX           float64
	MediaY           float64
	Sxy              float64
	Sxx              float64
	Beta1            float64
	Beta0            float64
	SCE              float64
	SCT              float64
	MSE              float64
	R2               float64
	R2Valido         bool
	Valores          []Observacion
	Predicciones     []float64
	Errores          []float64
	ErroresCuadrados []float64
}

func Calcular(valores []Observacion) (Resultado, error) {
	n := len(valores)
	if n < 2 {
		return Resultado{}, ErrDatosInsuficientes
	}

	var sumaX, sumaY float64
	for _, valor := range valores {
		sumaX += valor.X
		sumaY += valor.Y
	}
	mediaX := sumaX / float64(n)
	mediaY := sumaY / float64(n)

	var sxy, sxx, sct float64
	for _, valor := range valores {
		diferenciaX := valor.X - mediaX
		diferenciaY := valor.Y - mediaY
		sxy += diferenciaX * diferenciaY
		sxx += diferenciaX * diferenciaX
		sct += diferenciaY * diferenciaY
	}
	if sxx == 0 {
		return Resultado{}, ErrVarianzaXCero
	}

	beta1 := sxy / sxx
	beta0 := mediaY - beta1*mediaX

	resultado := Resultado{
		N:                n,
		MediaX:           mediaX,
		MediaY:           mediaY,
		Sxy:              sxy,
		Sxx:              sxx,
		Beta1:            beta1,
		Beta0:            beta0,
		SCT:              sct,
		R2Valido:         sct != 0,
		Valores:          append([]Observacion(nil), valores...),
		Predicciones:     make([]float64, n),
		Errores:          make([]float64, n),
		ErroresCuadrados: make([]float64, n),
	}

	var sce float64
	for i, valor := range valores {
		prediccion := Predecir(beta0, beta1, valor.X)
		errorObservacion := valor.Y - prediccion
		errorCuadrado := errorObservacion * errorObservacion
		resultado.Predicciones[i] = prediccion
		resultado.Errores[i] = errorObservacion
		resultado.ErroresCuadrados[i] = errorCuadrado
		sce += errorCuadrado
	}
	resultado.SCE = sce
	resultado.MSE = CalcularMSE(sce, n)
	resultado.R2, resultado.R2Valido = CalcularR2(sce, sct)

	return resultado, nil
}

func Predecir(beta0, beta1, x float64) float64 {
	return beta0 + beta1*x
}
