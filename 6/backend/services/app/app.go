package app

import (
	"context"
)

type Protocol interface {
	SetPublic(p int)
	SetText(text string)
	TransmutateText(trans int)
	GetD(c int) int
	GetText() string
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

func (a *App) SetPublic(p int) {
	a.p.SetPublic(p)
}
func (a *App) SetText(text string) {
	a.p.SetText(text)
}
func (a *App) TransmutateText(trans int) {
	a.p.TransmutateText(trans)
}
func (a *App) GetD(c int) int {
	return a.p.GetD(c)
}
func (a *App) GetText() string {
	return a.p.GetText()
}
