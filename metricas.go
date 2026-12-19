package main

func CalcularMSE(sce float64, cantidad int) float64 {
	if cantidad == 0 {
		return 0
	}
	return sce / float64(cantidad)
}

func CalcularR2(sce, sct float64) (float64, bool) {
	if sct == 0 {
		return 0, false
	}
	return 1 - sce/sct, true
}
