package cypher

import (
	"fmt"
	"testing"
)

func TestCypher(t *testing.T) {
	var s Shamir
	text := "123"
	s.SetPublic(1009)
	s.SetText(text)
	c1 := 7
	d1 := s.GetD(c1)
	c2 := 5
	d2 := s.GetD(c2)
	s.TransmutateText(c1)
	s.TransmutateText(c2)
	s.TransmutateText(d1)
	s.TransmutateText(d2)
	fmt.Println(text)
	fmt.Println(s.GetText())
}
