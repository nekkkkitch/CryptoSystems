package cypher

import (
	"fmt"
	"testing"
)

func TestCypher(t *testing.T) {
	var m MD5
	text := "123"

	fmt.Println(m.HashText(text))
}
