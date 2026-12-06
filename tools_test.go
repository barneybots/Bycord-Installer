package main

import (
	"archive/zip"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// withToolsRoot troca a pasta das ferramentas por uma temporária durante o teste, e o PATH do
// usuário por uma chave de teste no registro: os testes nunca mexem no PATH de verdade.
func withToolsRoot(t *testing.T, dir string) {
	old, oldKey := toolsRoot, userEnvKey
	toolsRoot = func() string { return dir }
	userEnvKey = testEnvKey
	t.Cleanup(func() {
		toolsRoot, userEnvKey = old, oldKey
		registry.DeleteKey(registry.CURRENT_USER, testEnvKey)
		registry.DeleteKey(registry.CURRENT_USER, testEnvParent)
	})
}

const (
	testEnvParent = `Software\BycordInstallerTest`
	testEnvKey    = testEnvParent + `\Environment`
)

func writeZip(t *testing.T, path string, files map[string]string) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	f.Close()
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.zip")
	writeZip(t, src, map[string]string{
		"node-v1-win-x64/node.exe":      "exe",
		"node-v1-win-x64/sub/README.md": "oi",
		"fora-da-pasta/ignorado.txt":    "x",
	})
	dest := filepath.Join(dir, "out")
	if err := extractZip(src, dest, "node-v1-win-x64"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "node.exe")); string(b) != "exe" {
		t.Fatal("node.exe não saiu na raiz")
	}
	if !exists(filepath.Join(dest, "sub", "README.md")) || exists(filepath.Join(dest, "ignorado.txt")) {
		t.Fatal("extração com strip errada")
	}

	evil := filepath.Join(dir, "evil.zip")
	writeZip(t, evil, map[string]string{"../fora.txt": "x"})
	if err := extractZip(evil, filepath.Join(dir, "out2"), ""); err == nil {
		t.Fatal("zip com ../ deveria ser recusado")
	}
}

func TestUsePortableToolsPath(t *testing.T) {
	root := t.TempDir()
	withToolsRoot(t, root)
	os.MkdirAll(filepath.Join(root, "git", "cmd"), 0o755)
	os.MkdirAll(filepath.Join(root, "node"), 0o755)

	t.Setenv("PATH", `C:\Windows\System32`)
	usePortableTools()
	usePortableTools() // de novo não pode duplicar
	got := filepath.SplitList(os.Getenv("PATH"))
	want := []string{filepath.Join(root, "git", "cmd"), filepath.Join(root, "node"), `C:\Windows\System32`}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("PATH = %v, esperado %v", got, want)
	}
}

// TestFerramentasDeVerdade baixa Git, Node e pnpm portáteis numa pasta temporária, com um PATH
// sem nenhuma delas, e depois clona e compila o Bycord só com elas. Precisa de internet: BYCORD_E2E=1.
func TestFerramentasDeVerdade(t *testing.T) {
	if os.Getenv("BYCORD_E2E") != "1" {
		t.Skip("defina BYCORD_E2E=1 para rodar")
	}
	root := filepath.Join(t.TempDir(), "tools")
	withToolsRoot(t, root)
	sys := os.Getenv("SystemRoot")
	t.Setenv("PATH", strings.Join([]string{filepath.Join(sys, "System32"), sys, filepath.Join(sys, "System32", "WindowsPowerShell", "v1.0")}, ";"))

	for _, r := range CheckRequirements() {
		if r.Found {
			t.Fatalf("%s não deveria ser achado com o PATH limpo (%s)", r.Name, r.Version)
		}
	}

	ctx := context.Background()
	last := ""
	err := installMissingTools(ctx, func(p ToolsProgress) {
		if s := p.Tool + " " + p.Phase; s != last {
			last = s
			t.Logf("%d/%d %s", p.Index, p.Total, s)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range CheckRequirements() {
		if !r.Found || !r.Portable {
			t.Fatalf("%s depois de baixar: %+v", r.Name, r)
		}
		t.Logf("%s %s (portátil)", r.Name, r.Version)
	}
	if p, _ := exec.LookPath("git"); !isInside(p, root) {
		t.Fatalf("o git achado não é o portátil: %s", p)
	}

	// Com elas, o modo Completo inteiro tem que funcionar.
	folder := filepath.Join(t.TempDir(), "Bycord")
	a := NewApp()
	var lines []string
	for _, s := range a.sourceSteps(folder) {
		if err := s.run(func(l string) { lines = append(lines, l) }); err != nil {
			if len(lines) > 25 {
				lines = lines[len(lines)-25:]
			}
			t.Fatalf("%s: %v\n%s", s.label, err, strings.Join(lines, "\n"))
		}
		t.Logf("ok: %s", s.label)
	}
	if !isBycordPatcher(repoPatcher(folder)) {
		t.Fatal("a build não gerou o patcher")
	}
}

func TestUserPath(t *testing.T) {
	root := t.TempDir()
	withToolsRoot(t, root)
	if userEnvKey == "Environment" {
		t.Fatal("o teste ia mexer no PATH de verdade")
	}

	// PATH que a pessoa já tinha, com uma entrada antiga das ferramentas que deve sumir.
	k, _, err := registry.CreateKey(registry.CURRENT_USER, testEnvKey, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(root, "node-velho")
	k.SetExpandStringValue("Path", `%USERPROFILE%\bin;`+old+`;C:\Outra`)
	k.Close()

	os.MkdirAll(filepath.Join(root, "git", "cmd"), 0o755)
	os.MkdirAll(filepath.Join(root, "pnpm"), 0o755)

	changed, err := addToolsToUserPath()
	if err != nil || !changed {
		t.Fatalf("primeira vez: changed=%v err=%v", changed, err)
	}
	if changed, _ := addToolsToUserPath(); changed {
		t.Fatal("rodar de novo não deveria mudar nada")
	}

	k, _ = registry.OpenKey(registry.CURRENT_USER, testEnvKey, registry.QUERY_VALUE)
	got, typ, _ := k.GetStringValue("Path")
	k.Close()
	want := strings.Join([]string{filepath.Join(root, "git", "cmd"), filepath.Join(root, "pnpm"), `%USERPROFILE%\bin`, `C:\Outra`}, ";")
	if got != want || typ != registry.EXPAND_SZ {
		t.Fatalf("PATH do usuário = %q (tipo %d), esperado %q", got, typ, want)
	}
}
