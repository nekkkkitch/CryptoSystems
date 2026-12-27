package app

import (
	"context"
)

type Protocol interface {
	SetPublic(q int) (int, int)
	SetText(text string)
	CypherText(k, d int) string
	DecypherText(c int) string
	GetD(c int) int
}

// App struct
type App struct {
	p   Protocol
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp(p Protocol) *App {
	app := &App{}
	app.p = p
	return app
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) SetPublic(p int) []int {
	p, b := a.p.SetPublic(p)
	return []int{p, b}
}
func (a *App) SetText(text string) {
	a.p.SetText(text)
}
func (a *App) CypherText(k, d int) string {
	return a.p.CypherText(k, d)
}
func (a *App) DecypherText(c int) string {
	return a.p.DecypherText(c)
}
func (a *App) GetD(c int) int {
	return a.p.GetD(c)
}
