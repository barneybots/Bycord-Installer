package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const shippedFlags = 0x0800 // o que o Discord.exe traz de fábrica: só DLLs do System32

// fakePhoenixExe monta o menor .exe de 64 bits que tem load config, com o campo de flags pedido.
func fakePhoenixExe(build uint32, flags uint16) []byte {
	le := binary.LittleEndian
	b := make([]byte, 0x600)
	copy(b, "MZ")
	le.PutUint32(b[0x3C:], 0x80)
	copy(b[0x80:], "PE\x00\x00")
	coff := b[0x84:]
	le.PutUint16(coff, 0x8664)
	le.PutUint16(coff[2:], 1) // uma seção
	le.PutUint32(coff[4:], build)
	le.PutUint16(coff[16:], 240)
	opt := b[0x98:]
	le.PutUint16(opt, 0x20B)
	le.PutUint32(opt[108:], 16)
	le.PutUint32(opt[112+10*8:], 0x1010) // load config
	le.PutUint32(opt[112+10*8+4:], 0x140)
	sec := b[0x98+240:]
	copy(sec, ".rdata")
	le.PutUint32(sec[8:], 0x200)
	le.PutUint32(sec[12:], 0x1000)
	le.PutUint32(sec[16:], 0x200)
	le.PutUint32(sec[20:], 0x400)
	le.PutUint16(b[0x410+flagsFieldStart:], flags)
	return b
}

// fakePC monta um Discord com o clássico e dois Phoenix, e uma DLL do Bycord feita "neste PC".
func fakePC(t *testing.T) (root string, exe string) {
	t.Helper()
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("APPDATA", filepath.Join(local, "Roaming"))
	root = filepath.Join(local, "Discord")
	put := func(path string, b []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(root, "app-1.0.9275", "resources", "app.asar"), []byte("ORIGINAL"))
	put(filepath.Join(root, "phoenix", "logs", "a.log"), []byte("dados, não é uma versão"))
	for i, v := range []string{"phoenix-2.0.99", "phoenix-2.0.101"} {
		put(filepath.Join(root, v, "discord-packaging.json"), []byte(`{"channel":"stable","runtime_executable":"Discord.exe"}`))
		put(filepath.Join(root, v, "Discord.exe"), fakePhoenixExe(uint32(100+i), shippedFlags))
	}
	put(filepath.Join(root, "launcher_settings.toml"), []byte("phoenix_retry = \"requested\"\ndistribution = \"app\"\n"))
	dll := filepath.Join(local, "minha-build.dll")
	put(dll, []byte("DLL do Bycord, com o nome Equicord dentro"))
	t.Setenv("BYCORD_PHOENIX_DLL", dll)
	return root, filepath.Join(root, "phoenix-2.0.101", "Discord.exe")
}

func runSteps(t *testing.T, steps []step) error {
	t.Helper()
	for _, s := range steps {
		if err := s.run(func(l string) { t.Log(s.label + ": " + l) }); err != nil {
			return err
		}
	}
	return nil
}

func tree(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			out[p], _ = os.ReadFile(p)
		}
		return nil
	})
	return out
}

func sameTree(t *testing.T, before, after map[string][]byte) {
	t.Helper()
	for p, b := range before {
		if !bytes.Equal(b, after[p]) {
			t.Errorf("%s mudou ou sumiu", p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			t.Errorf("sobrou %s", p)
		}
	}
}

func TestPhoenixAparecePertoDoClassico(t *testing.T) {
	root, _ := fakePC(t)
	list := FindDiscords()
	if len(list) != 2 {
		t.Fatalf("achei %d instalações, queria 2: %+v", len(list), list)
	}
	classic, phoenix := list[0], list[1]
	if classic.Branch != "stable" || classic.Runtime != "" || !classic.Opens {
		t.Errorf("clássico errado: %+v", classic)
	}
	if phoenix.Branch != "stable-phoenix" || phoenix.Version != "2.0.101" || phoenix.State != "clean" || phoenix.Opens || !phoenix.Supported {
		t.Errorf("Phoenix errado: %+v", phoenix)
	}
	os.WriteFile(filepath.Join(root, "launcher_settings.toml"), []byte(`distribution = "phoenix"`), 0o644)
	if list = FindDiscords(); list[0].Opens || !list[1].Opens {
		t.Error("não percebi que o atalho agora abre o Phoenix")
	}
}

func TestPhoenixAvulsoAntigoFicaSemSuporte(t *testing.T) {
	fakePC(t)
	app := filepath.Join(os.Getenv("LOCALAPPDATA"), "DiscordPhoenix", "app")
	os.MkdirAll(app, 0o755)
	os.WriteFile(filepath.Join(app, "Discord.exe"), fakePhoenixExe(1, shippedFlags), 0o644)
	if inst, err := findInstall("phoenix"); err == nil || inst.State != "unsupported" {
		t.Errorf("avulso antigo: %+v, %v", inst, err)
	}
	os.WriteFile(filepath.Join(app, "discord-packaging.json"), []byte(`{"runtime_executable":"Discord.exe"}`), 0o644)
	if inst, err := findInstall("phoenix"); err != nil || inst.State != "clean" {
		t.Errorf("avulso novo: %+v, %v", inst, err)
	}
}

func TestPhoenixInstalaReparaERemove(t *testing.T) {
	root, exe := fakePC(t)
	before := tree(t, root)
	a := NewApp()
	inst, err := findInstall("stable-phoenix")
	if err != nil {
		t.Fatal(err)
	}
	if err := runSteps(t, a.phoenixInstallSteps(inst, true)); err != nil {
		t.Fatal(err)
	}
	if inst, _ = findInstall("stable-phoenix"); inst.State != "bycord" || inst.Install != "rapido" {
		t.Fatalf("depois de instalar: %+v", inst)
	}
	if classic, _ := findInstall("stable"); classic.State != "clean" {
		t.Errorf("o clássico mudou: %+v", classic)
	}
	// Só dois bytes do executável mudam, e só a versão mais nova é tocada.
	after := tree(t, root)
	diff := 0
	for i := range before[exe] {
		if before[exe][i] != after[exe][i] {
			diff++
		}
	}
	if diff != 1 || len(after) != len(before)+2 {
		t.Errorf("mudaram %d bytes do exe e %d arquivos novos", diff, len(after)-len(before))
	}
	if rec, _ := os.ReadFile(filepath.Join(filepath.Dir(exe), flagsRecord)); string(rec) != "1118 2048 101" {
		t.Errorf("registro = %q", rec)
	}

	// Reparar por cima não perde o valor original.
	if err := runSteps(t, a.phoenixInstallSteps(inst, false)); err != nil {
		t.Fatal(err)
	}
	// Uma build mais nova não faz a que está instalada parecer de outro mod.
	os.WriteFile(os.Getenv("BYCORD_PHOENIX_DLL"), []byte("build nova, Equicord"), 0o644)
	if err := downloadPhoenix(context.Background(), func(string) {}); err != nil {
		t.Fatal(err)
	}
	if inst, _ = findInstall("stable-phoenix"); inst.State != "bycord" {
		t.Errorf("a build anterior virou %q", inst.Mod)
	}
	// O Bycord troca a própria DLL ao se atualizar dentro do Discord.
	os.WriteFile(loaderOf(exe), []byte("Equicord por dentro, "+loaderMark+" na marca"), 0o644)
	if inst, _ = findInstall("stable-phoenix"); inst.State != "bycord" {
		t.Errorf("a build que se atualizou sozinha virou %q", inst.Mod)
	}
	os.WriteFile(filepath.Join(filepath.Dir(exe), "version.dll.old-123"), []byte("resto"), 0o644)
	if err := runSteps(t, phoenixUninstallSteps(inst)); err != nil {
		t.Fatal(err)
	}
	sameTree(t, before, tree(t, root))
}

func TestPhoenixAbertoNaoMudaNada(t *testing.T) {
	root, exe := fakePC(t)
	a := NewApp()
	inst, _ := findInstall("stable-phoenix")
	before := tree(t, root)
	os.Chmod(exe, 0o444) // recusa escrita, como um executável em uso
	err := runSteps(t, a.phoenixInstallSteps(inst, true))
	os.Chmod(exe, 0o644)
	if err == nil {
		t.Fatal("instalou com o executável travado")
	}
	sameTree(t, before, tree(t, root))
}

func TestPhoenixOutroModEAtualizacao(t *testing.T) {
	_, exe := fakePC(t)
	dll := loaderOf(exe)
	for content, want := range map[string]string{"usa EQUICORD_HOME": "Equicord", "Sunbird aqui": "Sunbird", "nada": "outro mod"} {
		os.WriteFile(dll, []byte(content), 0o644)
		if inst, _ := findInstall("stable-phoenix"); inst.State != "other" || inst.Mod != want {
			t.Errorf("%q virou %s/%s", content, inst.State, inst.Mod)
		}
	}
	// Remover não mexe no mod dos outros.
	inst, _ := findInstall("stable-phoenix")
	if err := runSteps(t, phoenixUninstallSteps(inst)); err != nil || !exists(dll) {
		t.Errorf("mexi no outro mod: %v", err)
	}
	// O Discord trocou o executável depois da instalação: ele já é o original.
	if err := runSteps(t, NewApp().phoenixInstallSteps(inst, true)); err != nil {
		t.Fatal(err)
	}
	updated := fakePhoenixExe(999, shippedFlags|allowAppDir)
	os.WriteFile(exe, updated, 0o644)
	if err := uninstallPhoenix(exe); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(exe); !bytes.Equal(now, updated) {
		t.Error("alterei um executável que não era o da instalação")
	}
}

func TestPhoenixArquivoEstranho(t *testing.T) {
	root, exe := fakePC(t)
	os.WriteFile(exe, []byte("MZ nada a ver"), 0o644)
	before := tree(t, root)
	inst, _ := findInstall("stable-phoenix")
	if err := runSteps(t, NewApp().phoenixInstallSteps(inst, true)); err == nil || !strings.Contains(err.Error(), "não reconheci") {
		t.Errorf("erro = %v", err)
	}
	sameTree(t, before, tree(t, root))
	// Um nome com caminho no discord-packaging.json não leva para fora da pasta.
	os.WriteFile(filepath.Join(filepath.Dir(exe), "discord-packaging.json"), []byte(`{"runtime_executable":"..\\app-1.0.9275\\resources\\app.asar"}`), 0o644)
	if got := phoenixExe(filepath.Dir(exe)); got != "" {
		t.Errorf("aceitei %s", got)
	}
}

func TestCadaUmFechaSoOsSeus(t *testing.T) {
	root := `C:\Users\x\AppData\Local\Discord`
	classic := DiscordInstall{Branch: "stable", Path: root}
	phoenix := DiscordInstall{Branch: "stable-phoenix", Path: root, Runtime: phoenixRuntime}
	alone := DiscordInstall{Branch: "phoenix", Path: `C:\Users\x\AppData\Local\DiscordPhoenix\app`, Runtime: phoenixRuntime}
	for _, c := range []struct {
		path                    string
		classic, phoenix, alone bool
	}{
		{root + `\app-1.0.9275\Discord.exe`, true, false, false},
		{root + `\Discord.exe`, true, false, false},
		{root + `\phoenix-2.0.102170\Discord.exe`, false, true, false},
		{root + `\PHOENIX-2.0.99\discord_media.exe`, false, true, false},
		{root + `Canary\phoenix-2.0.1\Discord.exe`, false, false, false},
		{alone.Path + `\Discord.exe`, false, false, true},
		{"", false, false, false},
	} {
		if a, b, d := belongsTo(c.path, classic), belongsTo(c.path, phoenix), belongsTo(c.path, alone); a != c.classic || b != c.phoenix || d != c.alone {
			t.Errorf("%s: clássico %v, Phoenix %v, avulso %v", c.path, a, b, d)
		}
	}
}

// Só lê: confere que o formato do Phoenix instalado neste PC é reconhecido.
func TestPhoenixDestePCSoLeitura(t *testing.T) {
	for _, d := range FindDiscords() {
		if d.Runtime != phoenixRuntime || !d.Supported {
			continue
		}
		for _, exe := range phoenixExes(d.Path) {
			flags, err := readLoadFlags(exe)
			if err != nil {
				t.Errorf("%s: %v", exe, err)
			}
			t.Logf("%s %s: offset %#x, flags %#04x, build %08x, estado %s", d.Name, versionOf(exe), flags.offset, flags.value, flags.build, d.State)
		}
	}
}

// BYCORD_TEST_PHOENIX=<cópia da pasta do Phoenix> BYCORD_PHOENIX_DLL=<dll>: instala e remove numa cópia de verdade.
func TestPhoenixCopiaDeVerdade(t *testing.T) {
	dir := os.Getenv("BYCORD_TEST_PHOENIX")
	if dir == "" {
		t.Skip("defina BYCORD_TEST_PHOENIX com uma cópia da pasta do Phoenix")
	}
	if strings.HasPrefix(strings.ToLower(filepath.Clean(dir)), strings.ToLower(os.Getenv("LOCALAPPDATA")+`\discord`)) {
		t.Fatal("isso é o Discord de verdade; use uma cópia")
	}
	t.Setenv("APPDATA", t.TempDir())
	exe := phoenixExe(dir)
	sum := func() string {
		b, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		return sha256Hex(b)
	}
	before := sum()
	if err := downloadPhoenix(context.Background(), func(l string) { t.Log(l) }); err != nil {
		t.Fatal(err)
	}
	if err := installPhoenix(exe, phoenixLoaderPath()); err != nil {
		t.Fatal(err)
	}
	if err := verifyPhoenix(exe); err != nil {
		t.Fatal(err)
	}
	if sum() == before {
		t.Error("o executável não mudou ao instalar")
	}
	if err := uninstallPhoenix(exe); err != nil {
		t.Fatal(err)
	}
	if sum() != before || exists(loaderOf(exe)) || exists(filepath.Join(dir, flagsRecord)) {
		t.Error("não voltou ao original")
	}
}
