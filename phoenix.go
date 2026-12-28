package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// O Discord Phoenix é o cliente novo do Discord, em Rust, sem app.asar. O Bycord entra nele como uma
// DLL: ela vai para a pasta do Phoenix com o nome version.dll, e um bit no Discord.exe deixa o Windows
// carregar DLLs dessa pasta. O valor original do bit fica guardado para desinstalar.
//
// Achar a pasta, ligar e desligar o bit seguem o Equilotl (https://github.com/Equicord/Equilotl,
// GPL-3.0-or-later). O registro tem o mesmo nome e formato do equicord-inject, então um sabe
// desfazer o que o outro fez.

const (
	phoenixRuntime = "phoenix"
	phoenixSuffix  = "-phoenix" // o Phoenix do Discord normal é o branch "stable-phoenix"

	phoenixAPI   = "https://api.github.com/repos/barneybots/Bycord-Phoenix/releases/latest"
	phoenixAsset = "bycord-phoenix.dll"

	loaderName      = "version.dll"
	loaderMark      = "Bycord for Discord Phoenix" // a constante MARK do Bycord-Phoenix
	flagsRecord     = "equicord-loadcfg.bak"
	allowAppDir     = 0x0200 // LOAD_LIBRARY_SEARCH_APPLICATION_DIR
	flagsFieldStart = 0x4E   // DependentLoadFlags dentro do load config de um exe de 64 bits
)

var errNotPublished = errors.New("o Bycord para o Phoenix ainda não foi publicado; nada foi alterado no Discord")

/* ---------------- Achar ---------------- */

// phoenixExe devolve o executável do Phoenix que mora em dir, ou "" se dir não é um Phoenix.
func phoenixExe(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "discord-packaging.json"))
	if err != nil {
		return ""
	}
	var packaging struct {
		Exe string `json:"runtime_executable"`
	}
	// O nome vem de um arquivo do Discord: só vale se for um nome simples, sem caminho.
	if json.Unmarshal(b, &packaging) != nil || packaging.Exe == "" || filepath.Base(packaging.Exe) != packaging.Exe {
		return ""
	}
	if exe := filepath.Join(dir, packaging.Exe); exists(exe) {
		return exe
	}
	return ""
}

// phoenixExes lista os Phoenix de uma instalação, do mais novo para o mais antigo. O avulso mora na
// própria pasta; o que vem com o Discord mora em pastas phoenix-x.y.z, ao lado das app-x.y.z.
func phoenixExes(root string) []string {
	if exe := phoenixExe(root); exe != "" {
		return []string{exe}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var exes []string
	for _, e := range entries {
		if e.IsDir() && phoenixVersion(e.Name()) != "" {
			if exe := phoenixExe(filepath.Join(root, e.Name())); exe != "" {
				exes = append(exes, exe)
			}
		}
	}
	sort.Slice(exes, func(i, j int) bool { return versionLess(versionOf(exes[j]), versionOf(exes[i])) })
	return exes
}

// phoenixVersion tira a versão do nome da pasta ("phoenix-2.0.1" → "2.0.1"), ou "" se não é uma.
func phoenixVersion(folder string) string {
	v, ok := strings.CutPrefix(strings.ToLower(folder), "phoenix-")
	if !ok || v == "" || v[0] < '0' || v[0] > '9' {
		return ""
	}
	return v
}

func versionOf(exe string) string { return phoenixVersion(filepath.Base(filepath.Dir(exe))) }

// findPhoenix descreve o Phoenix instalado em root, ou nil se não houver nenhum.
func findPhoenix(root, branch, name string) *DiscordInstall {
	exes := phoenixExes(root)
	if len(exes) == 0 {
		return nil
	}
	inst := &DiscordInstall{Branch: branch, Name: name, Path: root, Version: versionOf(exes[0]), Runtime: phoenixRuntime, Supported: true}
	inst.State, inst.Mod = phoenixState(exes[0])
	if inst.State != "clean" {
		inst.ModPath = loaderOf(exes[0])
	}
	if inst.State == "bycord" {
		inst.Install = "rapido"
	}
	return inst
}

var distributionRe = regexp.MustCompile(`(?m)^\s*distribution\s*=\s*"(\w+)"`)

// opensPhoenix diz se o atalho do Discord abre o Phoenix. Quem escolhe é a pessoa, dentro do Discord.
func opensPhoenix(root string) bool {
	b, _ := os.ReadFile(filepath.Join(root, "launcher_settings.toml"))
	m := distributionRe.FindSubmatch(b)
	return m != nil && string(m[1]) == "phoenix"
}

/* ---------------- O que está instalado ---------------- */

func loaderOf(exe string) string { return filepath.Join(filepath.Dir(exe), loaderName) }

// phoenixState descobre qual mod está na pasta do Phoenix. A DLL é nossa quando o sha256 dela é de uma
// que este instalador já baixou, ou quando ela traz a marca do Bycord: o Bycord se atualiza sozinho
// dentro do Discord, e essa versão nova o instalador nunca viu.
func phoenixState(exe string) (state, mod string) {
	b, err := os.ReadFile(loaderOf(exe))
	if errors.Is(err, os.ErrNotExist) {
		return "clean", ""
	}
	if err != nil {
		return "other", "outro mod"
	}
	if isKnownLoader(sha256Hex(b)) || bytes.Contains(b, []byte(loaderMark)) {
		return "bycord", "Bycord"
	}
	lower := bytes.ToLower(b)
	switch {
	case bytes.Contains(lower, []byte("equicord")):
		return "other", "Equicord"
	case bytes.Contains(lower, []byte("sunbird")):
		return "other", "Sunbird"
	}
	return "other", "outro mod"
}

func phoenixDataDir() string { return filepath.Join(bycordDataDir(), "phoenix") }

func phoenixLoaderPath() string { return filepath.Join(phoenixDataDir(), phoenixAsset) }

func knownLoadersPath() string { return filepath.Join(phoenixDataDir(), "sha256.txt") }

func isKnownLoader(sum string) bool {
	b, _ := os.ReadFile(knownLoadersPath())
	return contains(strings.Fields(string(b)), sum)
}

func rememberLoader(sum string) error {
	if isKnownLoader(sum) {
		return nil
	}
	f, err := os.OpenFile(knownLoadersPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(sum + "\n")
	return errors.Join(err, f.Close())
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

/* ---------------- Baixar ---------------- */

// downloadPhoenix guarda a DLL mais nova em %APPDATA%\Bycord\phoenix. Ela só troca a anterior depois
// que o sha256 publicado pelo GitHub bater.
func downloadPhoenix(ctx context.Context, log func(string)) error {
	if err := os.MkdirAll(phoenixDataDir(), 0o755); err != nil {
		return err
	}
	tmp := phoenixLoaderPath() + ".download"
	defer os.Remove(tmp)

	var sum string
	// Para testar uma build feita neste PC antes de publicar.
	if local := os.Getenv("BYCORD_PHOENIX_DLL"); local != "" {
		b, err := os.ReadFile(local)
		if err != nil {
			return fmt.Errorf("não consegui ler a build local: %w", err)
		}
		if err := os.WriteFile(tmp, b, 0o644); err != nil {
			return err
		}
		sum = sha256Hex(b)
		log("Usando a build local " + local)
	} else {
		rel, asset, err := ghAsset(ctx, phoenixAPI, regexp.MustCompile("^"+regexp.QuoteMeta(phoenixAsset)+"$"))
		if err != nil {
			if strings.Contains(err.Error(), "404") {
				return errNotPublished
			}
			return fmt.Errorf("não consegui ver a versão mais nova no GitHub: %w", err)
		}
		log("Versão encontrada: " + rel.TagName)
		last := int64(-1)
		sum, err = downloadWithProgress(ctx, asset.URL, tmp, func(done, size int64) {
			if pct := done * 100 / max(size, 1); size > 0 && pct/10 != last {
				last = pct / 10
				log(fmt.Sprintf("%d de %d MB", done>>20, size>>20))
			}
		})
		if err != nil {
			return fmt.Errorf("falhou ao baixar o Bycord para o Phoenix: %w", err)
		}
		if !strings.EqualFold(sum, asset.SHA256) {
			return errors.New("o arquivo baixado não bate com o sha256 publicado no GitHub; tente de novo")
		}
	}
	// Anota antes de trocar: assim uma DLL nossa nunca aparece como mod de outra pessoa.
	if err := rememberLoader(sum); err != nil {
		return err
	}
	return os.Rename(tmp, phoenixLoaderPath())
}

/* ---------------- Aplicar e remover ---------------- */

// loadFlags é o campo do Discord.exe que diz de onde o Windows pode carregar as DLLs dele.
type loadFlags struct {
	offset int64
	value  uint16
	build  uint32
}

func readLoadFlags(exe string) (loadFlags, error) {
	fail := fmt.Errorf("não reconheci o formato do %s; esse Phoenix pode ser novo demais", filepath.Base(exe))
	f, err := pe.Open(exe)
	if err != nil {
		return loadFlags{}, fmt.Errorf("%w (%v)", fail, err)
	}
	defer f.Close()

	opt, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || opt.NumberOfRvaAndSizes <= pe.IMAGE_DIRECTORY_ENTRY_LOAD_CONFIG {
		return loadFlags{}, fail
	}
	dir := opt.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_LOAD_CONFIG]
	if dir.VirtualAddress == 0 || dir.Size < flagsFieldStart+2 {
		return loadFlags{}, fail
	}
	for _, s := range f.Sections {
		if dir.VirtualAddress < s.VirtualAddress || dir.VirtualAddress-s.VirtualAddress >= s.VirtualSize {
			continue
		}
		at := int64(dir.VirtualAddress-s.VirtualAddress) + flagsFieldStart
		b := make([]byte, 2)
		if _, err := s.ReadAt(b, at); err != nil {
			return loadFlags{}, fail
		}
		return loadFlags{offset: int64(s.Offset) + at, value: binary.LittleEndian.Uint16(b), build: f.TimeDateStamp}, nil
	}
	return loadFlags{}, fail
}

func writeFlags(f *os.File, offset int64, value uint16) error {
	if _, err := f.WriteAt(binary.LittleEndian.AppendUint16(nil, value), offset); err != nil {
		return err
	}
	return f.Sync()
}

// openForPatch abre o executável para escrever: falha, sem alterar nada, se o Phoenix estiver aberto.
func openForPatch(exe string) (*os.File, error) {
	f, err := os.OpenFile(exe, os.O_RDWR, 0)
	if err != nil {
		return nil, busy(fmt.Errorf("não consegui alterar o %s: %w", filepath.Base(exe), err))
	}
	return f, nil
}

// installPhoenix coloca a DLL na pasta do Phoenix. O bit é o último passo: se algo falhar antes dele, a
// DLL sai e o Discord continua como estava.
func installPhoenix(exe, loader string) error {
	flags, err := readLoadFlags(exe)
	if err != nil {
		return err
	}
	f, err := openForPatch(exe)
	if err != nil {
		return err
	}
	defer f.Close()

	target, record := loaderOf(exe), filepath.Join(filepath.Dir(exe), flagsRecord)
	replacing := exists(target)
	staged := target + ".new"
	defer os.Remove(staged)
	if err := copyFile(loader, staged); err != nil {
		return fmt.Errorf("não consegui copiar o Bycord para a pasta do Phoenix: %w", err)
	}

	needsFlag := flags.value&allowAppDir == 0
	if needsFlag {
		saved := fmt.Sprintf("%d %d %d", flags.offset, flags.value, flags.build)
		if err := os.WriteFile(record, []byte(saved), 0o644); err != nil {
			return fmt.Errorf("não consegui guardar o valor original do Discord: %w", err)
		}
	}
	if err := os.Rename(staged, target); err != nil {
		if needsFlag {
			os.Remove(record)
		}
		return busy(fmt.Errorf("não consegui colocar o Bycord na pasta do Phoenix: %w", err))
	}
	if !needsFlag {
		return nil
	}
	if err := writeFlags(f, flags.offset, flags.value|allowAppDir); err != nil {
		if !replacing {
			os.Remove(target)
		}
		return fmt.Errorf("não consegui alterar o %s: %w", filepath.Base(exe), err)
	}
	return nil
}

// uninstallPhoenix tira a DLL e devolve o valor original do executável. Se o Discord trocou o
// executável depois da instalação, ele já é o original e não é mexido.
func uninstallPhoenix(exe string) error {
	dir := filepath.Dir(exe)
	f, err := openForPatch(exe)
	if err != nil {
		return err
	}
	defer f.Close()

	record := filepath.Join(dir, flagsRecord)
	offset, value, build, saved := readFlagsRecord(record)
	var now loadFlags
	if saved {
		if now, err = readLoadFlags(exe); err != nil {
			return err
		}
	}
	if err := os.Remove(loaderOf(exe)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return busy(fmt.Errorf("não consegui remover o Bycord: %w", err))
	}
	if saved && now.offset == offset && now.build == build && value&allowAppDir == 0 && now.value == value|allowAppDir {
		if err := writeFlags(f, offset, value); err != nil {
			return fmt.Errorf("não consegui restaurar o %s: %w", filepath.Base(exe), err)
		}
	}
	// Restos que o próprio mod deixa ao se atualizar com o Discord aberto.
	old, _ := filepath.Glob(filepath.Join(dir, loaderName+".old-*"))
	for _, p := range append(old, record) {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return busy(fmt.Errorf("não consegui remover %s: %w", filepath.Base(p), err))
		}
	}
	return nil
}

func readFlagsRecord(path string) (offset int64, value uint16, build uint32, ok bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	fields := strings.Fields(string(b))
	if len(fields) != 3 {
		return
	}
	o, err1 := strconv.ParseInt(fields[0], 10, 64)
	v, err2 := strconv.ParseUint(fields[1], 10, 16)
	t, err3 := strconv.ParseUint(fields[2], 10, 32)
	if errors.Join(err1, err2, err3) != nil {
		return
	}
	return o, uint16(v), uint32(t), true
}

func verifyPhoenix(exe string) error {
	if state, mod := phoenixState(exe); state != "bycord" {
		return fmt.Errorf("a pasta do Phoenix não ficou com o Bycord (encontrei %q)", mod)
	}
	flags, err := readLoadFlags(exe)
	if err != nil {
		return err
	}
	if flags.value&allowAppDir == 0 {
		return errors.New("o Discord.exe ainda não deixa carregar o Bycord")
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

/* ---------------- Etapas ---------------- */

func latestPhoenix(inst DiscordInstall) (string, error) {
	// Procura de novo a cada etapa: o Phoenix pode se atualizar entre abrir o instalador e aplicar.
	if exes := phoenixExes(inst.Path); len(exes) > 0 {
		return exes[0], nil
	}
	return "", fmt.Errorf("não achei mais o %s em %s", inst.Name, inst.Path)
}

// phoenixInstallSteps baixa antes de fechar o Phoenix: sem internet, nada muda.
func (a *App) phoenixInstallSteps(inst DiscordInstall, download bool) []step {
	var steps []step
	if download || !exists(phoenixLoaderPath()) {
		steps = append(steps, step{"Baixando o Bycord", func(log func(string)) error { return downloadPhoenix(a.context(), log) }})
	}
	return append(steps, closeStep(inst),
		step{"Aplicando no Phoenix", func(log func(string)) error {
			exe, err := latestPhoenix(inst)
			if err != nil {
				return err
			}
			log("Pasta: " + filepath.Dir(exe))
			return installPhoenix(exe, phoenixLoaderPath())
		}},
		step{"Conferindo", func(log func(string)) error {
			exe, err := latestPhoenix(inst)
			if err != nil {
				return err
			}
			if err := verifyPhoenix(exe); err != nil {
				return err
			}
			log("O " + inst.Name + " agora carrega o Bycord.")
			return nil
		}},
	)
}

func phoenixUninstallSteps(inst DiscordInstall) []step {
	// As pastas de versões antigas também são limpas; as que têm outro mod ficam como estão.
	return []step{closeStep(inst),
		{"Removendo o Bycord", func(log func(string)) error {
			for _, exe := range phoenixExes(inst.Path) {
				if state, _ := phoenixState(exe); state != "bycord" {
					continue
				}
				if err := uninstallPhoenix(exe); err != nil {
					return err
				}
				log("Limpo: " + filepath.Dir(exe))
			}
			return nil
		}},
		{"Conferindo", func(log func(string)) error {
			for _, exe := range phoenixExes(inst.Path) {
				if state, _ := phoenixState(exe); state == "bycord" {
					return fmt.Errorf("o Bycord ainda está em %s", filepath.Dir(exe))
				}
			}
			log("O " + inst.Name + " voltou ao original.")
			return nil
		}},
	}
}
