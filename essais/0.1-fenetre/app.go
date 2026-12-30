package main

import (
	"context"
	"errors"
	"os"
	"runtime"

	"calimehv-essai/internal/bloc"
)

// App is the object bound to the page. Its methods are callable from JavaScript.
type App struct {
	ctx context.Context
}

// Infos is what the page shows. JSON names are used by frontend/dist/index.html.
type Infos struct {
	Systeme         string `json:"systeme"`
	Architecture    string `json:"architecture"`
	WebView         string `json:"webview"`
	CheminExe       string `json:"cheminExe"`
	Reglages        string `json:"reglages"`        // JSON text, empty when there is none
	MessageReglages string `json:"messageReglages"` // shown when Reglages is empty
}

// NewApp creates the app object.
func NewApp() *App {
	return &App{}
}

// startup is called by Wails when the window opens.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetInfos returns the system details and the settings block of this executable.
func (a *App) GetInfos() Infos {
	infos := Infos{
		Systeme:      runtime.GOOS,
		Architecture: runtime.GOARCH,
		// Wails v2 has no public call for the WebView2 version: not read yet.
		WebView: "non lue (Wails v2 ne fournit pas cette information)",
	}

	exe, err := os.Executable()
	if err != nil {
		infos.CheminExe = "inconnu: " + err.Error()
	} else {
		infos.CheminExe = exe
	}

	js, err := bloc.Read(exe)
	switch {
	case err == nil:
		infos.Reglages = string(js)
	case errors.Is(err, bloc.ErrAucunBloc):
		infos.MessageReglages = "aucun bloc de réglages"
	default:
		infos.MessageReglages = "erreur de lecture : " + err.Error()
	}
	return infos
}
