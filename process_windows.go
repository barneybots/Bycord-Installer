package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var discordExe = map[string]string{
	"stable":      "Discord.exe",
	"ptb":         "DiscordPTB.exe",
	"canary":      "DiscordCanary.exe",
	"development": "DiscordDevelopment.exe",
}

// discordProcesses lista os processos da instalação.
// Assim fechar o Canary nunca fecha o Discord normal, e fechar o Phoenix nunca fecha o clássico.
func discordProcesses(inst DiscordInstall) []uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)

	var pids []uint32
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		if belongsTo(processPath(entry.ProcessID), inst) {
			pids = append(pids, entry.ProcessID)
		}
	}
	return pids
}

// isUnderRoot diz se um executável fica dentro da pasta da instalação.
// A barra no fim impede que "Discord" case com "DiscordCanary" ou "DiscordPhoenix".
func isUnderRoot(path, root string) bool {
	if path == "" || root == "" {
		return false
	}
	prefix := strings.ToLower(filepath.Clean(root)) + `\`
	return strings.HasPrefix(strings.ToLower(filepath.Clean(path)), prefix)
}

// belongsTo diz se um executável é da instalação. O clássico (app-x.y.z) e o Phoenix (phoenix-x.y.z)
// moram na mesma pasta: cada um só responde pelos seus.
func belongsTo(path string, inst DiscordInstall) bool {
	if !isUnderRoot(path, inst.Path) {
		return false
	}
	rel, err := filepath.Rel(strings.ToLower(filepath.Clean(inst.Path)), strings.ToLower(filepath.Clean(path)))
	if err != nil {
		return false
	}
	folder, _, _ := strings.Cut(rel, `\`)
	inPhoenix := phoenixVersion(folder) != ""
	if inst.Runtime == phoenixRuntime {
		return inPhoenix || inst.Branch == "phoenix"
	}
	return !inPhoenix
}

func processPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_PATH*2)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

// closeDiscord encerra os processos da instalação e espera eles saírem.
func closeDiscord(inst DiscordInstall) bool {
	pids := discordProcesses(inst)
	if len(pids) == 0 {
		return false
	}
	for _, pid := range pids {
		if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid); err == nil {
			windows.TerminateProcess(h, 0)
			windows.CloseHandle(h)
		}
	}
	for i := 0; i < 20 && len(discordProcesses(inst)) > 0; i++ {
		time.Sleep(250 * time.Millisecond)
	}
	// O Windows às vezes demora um pouco para soltar os arquivos.
	time.Sleep(500 * time.Millisecond)
	return true
}

// startDiscord abre o Discord pelo Update.exe, como o atalho do menu Iniciar faz. Com o Phoenix, quem
// abre é o Discord.exe da raiz, que escolhe entre o clássico e o Phoenix conforme a pessoa deixou.
func startDiscord(inst DiscordInstall) error {
	exe, ok := discordExe[strings.TrimSuffix(inst.Branch, phoenixSuffix)]
	if !ok {
		exe = "Discord.exe"
	}
	cmd := exec.Command(filepath.Join(inst.Path, "Update.exe"), "--processStart", exe)
	if inst.Runtime == phoenixRuntime {
		cmd = exec.Command(filepath.Join(inst.Path, exe))
	}
	hideWindow(cmd)
	return cmd.Start()
}
