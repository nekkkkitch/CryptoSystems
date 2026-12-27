package cypher

import (
	"4/backend/services/operations"
	"log/slog"
)

type Elgamal struct {
	Modulus  int
	Base     int
	Message  []int
	CurrentR int
}

func (e *Elgamal) SetPublic(q int) (int, int) {
	if !operations.IsPrime(q) {
		slog.Error("q not prime")
		return -1, -1
	}
	e.Modulus = 2*q + 1
	if !operations.IsPrime(e.Modulus) {
		slog.Error("p is not prime, choose another q")
		return -1, -1
	}
	for i := 2; i < 999999; i++ {
		if modPow(i, q, e.Modulus) != 1 {
			e.Base = i
			break
		}
	}
	return e.Modulus, e.Base
}

func (s *Elgamal) SetText(text string) {
	runed := []rune(text)
	msg := make([]int, len(runed))
	for i := range runed {
		msg[i] = int(runed[i])
	}
	s.Message = msg
}

func (e *Elgamal) CypherText(k, d int) string {
	if k < 2 || k >= e.Modulus-2 {
		slog.Error("bad k")
		return ""
	}
	slog.Info("before", "msg", e.Message)
	for i := range e.Message {
		e.Message[i] = (modPow(d, k, e.Modulus) * (e.Message[i] % e.Modulus)) % e.Modulus
	}
	e.CurrentR = modPow(e.Base, k, e.Modulus)
	slog.Info("after", "msg", e.Message)
	return intToString(e.Message)
}

func (e *Elgamal) DecypherText(c int) string {
	runed := make([]rune, len(e.Message))
	for i := range runed {
		e.Message[i] = ((e.Message[i] % e.Modulus) * modPow(e.CurrentR, e.Modulus-1-c, e.Modulus)) % e.Modulus
	}
	for i := range e.Message {
		runed[i] = rune(e.Message[i])
	}
	slog.Info("after decypher", "msg", e.Message)
	return string(runed)
}

func (e *Elgamal) GetD(c int) int {
	d := modPow(e.Base, c, e.Modulus)
	return d
}

func modPow(num, pow, mod int) int {
	mul := num
	for range pow - 1 {
		num = (num * mul) % mod
	}
	return num
}

func intToString(word []int) string {
	runes := make([]rune, len(word))
	for i := range word {
		runes[i] = rune(word[i])
	}
	return string(runes)
}
