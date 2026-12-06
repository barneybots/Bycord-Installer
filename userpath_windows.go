package main

import (
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Depois de baixar as ferramentas portáteis, elas entram no PATH do usuário (HKCU\Environment),
// para "pnpm", "node" e "git" funcionarem direto em qualquer terminal novo. Não precisa de
// administrador e não mexe no PATH do sistema, que continua tendo prioridade.

// userEnvKey é uma variável para os testes usarem uma chave temporária em vez do PATH de verdade.
var userEnvKey = `Environment`

// addToolsToUserPath põe as pastas das ferramentas no começo do PATH do usuário, sem repetir.
// Devolve true se mudou alguma coisa.
func addToolsToUserPath() (bool, error) {
	var dirs []string
	for _, t := range portableTools {
		if d := toolBinDir(t); exists(d) {
			dirs = append(dirs, d)
		}
	}
	if len(dirs) == 0 {
		return false, nil
	}

	k, _, err := registry.CreateKey(registry.CURRENT_USER, userEnvKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, err
	}
	defer k.Close()

	current, valType, err := k.GetStringValue("Path")
	if err == registry.ErrNotExist {
		current, valType, err = "", registry.EXPAND_SZ, nil
	}
	if err != nil {
		return false, err
	}

	merged := mergeUserPath(current, dirs, toolsRoot())
	if merged == current {
		return false, nil
	}
	if valType == registry.SZ {
		err = k.SetStringValue("Path", merged)
	} else {
		err = k.SetExpandStringValue("Path", merged)
	}
	if err != nil {
		return false, err
	}
	broadcastEnvironmentChange()
	return true, nil
}

// mergeUserPath põe dirs no começo de current e tira entradas antigas que apontem para dentro de root
// (por exemplo, de uma versão anterior das ferramentas). O resto fica como estava, na mesma ordem.
func mergeUserPath(current string, dirs []string, root string) string {
	out := append([]string{}, dirs...)
	for _, p := range strings.Split(current, ";") {
		if strings.TrimSpace(p) == "" {
			continue
		}
		expanded, err := registry.ExpandString(p)
		if err != nil {
			expanded = p
		}
		if isInside(filepath.Clean(expanded), root) {
			continue
		}
		out = append(out, p)
	}
	return strings.Join(out, ";")
}

var procSendMessageTimeout = user32.NewProc("SendMessageTimeoutW")

// broadcastEnvironmentChange avisa o Windows (o Explorer) que o PATH mudou: terminais abertos
// depois disso já enxergam as ferramentas, sem reiniciar o PC.
func broadcastEnvironmentChange() {
	const (
		hwndBroadcast   = 0xffff
		wmSettingChange = 0x001A
		smtoAbortIfHung = 0x0002
	)
	env, _ := windows.UTF16PtrFromString("Environment")
	var result uintptr
	procSendMessageTimeout.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(env)), smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
}
