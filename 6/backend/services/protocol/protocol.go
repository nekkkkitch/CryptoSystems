package cypher

import (
	"crypto"
)

type MD5 struct {
	Hash string
}

func (m *MD5) HashText(text string) string {
	md := crypto.MD5.New()
	m.Hash = string(md.Sum([]byte(text)))
	return m.Hash
}
