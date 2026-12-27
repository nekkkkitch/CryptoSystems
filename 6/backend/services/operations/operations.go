package operations

import "math"

func ModPow(num, pow, mod int) int {
	mul := num
	for range pow - 1 {
		num = (num * mul) % mod
	}
	return num
}

func GCD(first, second int, x, y *int) int {
	if first == 0 {
		*x = 0
		*y = 1
		return second
	}
	x1 := new(int)
	y1 := new(int)
	d := GCD(second%first, first, x1, y1)
	*x = *y1 - (second/first)**x1
	*y = *x1
	return d
}

func Inverse(e, z int) int {
	x := new(int)
	y := new(int)
	if GCD(e, z, x, y) != 1 {
		return -1
	}
	return *x
}

func getPrimeDividers(num int) map[int]int {
	dividers := map[int]int{}
	for num > 1 {
		for i := 2; i <= num; i++ {
			if num%i == 0 {
				dividers[i] += 1
				num /= i
				break
			}
		}
	}
	return dividers
}

func EulerFunction(num int) int {
	divs := getPrimeDividers(num)

	toRet := num
	for k := range divs {
		toRet = toRet * (k - 1) / k
	}
	return toRet
}

func IsRelativlyPrime(a, b int) bool {
	x := new(int)
	y := new(int)
	if GCD(a, b, x, y) == 1 {
		return true
	}
	return false
}

func IsPrime(a int) bool {
	up := int(math.Sqrt(float64(a)))
	for i := 2; i <= up; i++ {
		if a%i == 0 {
			return false
		}
	}
	return true
}
