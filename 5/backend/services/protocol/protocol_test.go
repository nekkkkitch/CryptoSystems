package cypher

import (
	"fmt"
	"testing"
)

func TestCypher(t *testing.T) {
	var e Elgamal
	text := "123"
	e.SetPublic(89)
	c := 13
	d := e.GetD(c)
	k := 7
	e.SetText(text)
	e.CypherText(k, d)
	fmt.Println(e.Message)
	decText := e.DecypherText(c)
	fmt.Println(decText)
}
