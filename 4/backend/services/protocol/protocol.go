package cypher

import (
	"4/backend/services/operations"
	"log/slog"
)

type Shamir struct {
	Modulus int
	Message []int
}

func (s *Shamir) SetPublic(p int) {
	s.Modulus = p
	slog.Info("modulus", "p", s.Modulus)
}

func (s *Shamir) SetText(text string) {
	runed := []rune(text)
	msg := make([]int, len(runed))
	for i := range runed {
		msg[i] = int(runed[i])
	}
	s.Message = msg
}

func (s *Shamir) TransmutateText(trans int) {
	slog.Info("Before", "msg", s.Message)
	for i := range s.Message {
		s.Message[i] = modPow(s.Message[i], trans, s.Modulus)
	}
	slog.Info("after", "msg", s.Message)
}

func (s *Shamir) GetD(c int) int {
	var d int
	var y int
	g := operations.GCD(c, s.Modulus-1, &d, &y)
	if g != 1 {
		slog.Error("C не взаимно простое с p-1")
		return -1
	}
	if d < 0 {
		d += s.Modulus - 1
	}
	slog.Info("Deing", "d", d, "g", g)
	return d
}

func (s *Shamir) GetText() string {
	runed := make([]rune, len(s.Message))
	for i := range s.Message {
		runed[i] = rune(s.Message[i])
	}
	return string(runed)
}

func modPow(num, pow, mod int) int {
	mul := num
	for range pow - 1 {
		num = (num * mul) % mod
	}
	return num
}
