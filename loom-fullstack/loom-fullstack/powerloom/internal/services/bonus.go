package services

func Calculate(isFirst, prevPresent bool) int {
	if isFirst {
		return 50
	}
	if prevPresent {
		return 10
	}
	return 50
}

func ToRupees(p int) float64 {
	return float64(p) / 1000 * 100
}
