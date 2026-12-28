package main

import "golang.org/x/sys/windows"

// O fundo de vidro (acrílico) da janela só existe a partir do Windows 11 22H2.
const firstGlassBuild = 22621

func glassSupported() bool { return windows.RtlGetVersion().BuildNumber >= firstGlassBuild }

// Glass diz à interface se a janela é de vidro; sem ele, o fundo é preto sólido.
func (a *App) Glass() bool { return glassSupported() }
