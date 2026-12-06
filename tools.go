package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Ferramentas portáteis do modo Completo. Quando falta Git, Node ou pnpm, o instalador baixa versões
// portáteis das fontes oficiais para %APPDATA%\Bycord\tools e confere o sha256 de cada arquivo.
// Nada é instalado no Windows: as pastas só entram no PATH do usuário (userpath_windows.go), para
// "pnpm add" e afins funcionarem direto no terminal. O instalador põe elas na frente do PATH dos
// comandos que roda, e o atualizador do Bycord procura nelas (src/main/updater/bycordTools.ts),
// então funciona mesmo com um terminal ou Discord que foi aberto antes.

// toolsRoot é uma variável para os testes poderem usar uma pasta temporária.
var toolsRoot = func() string { return filepath.Join(bycordDataDir(), "tools") }

type toolSpec struct {
	key      string // pasta dentro de tools
	name     string // como aparece na tela (igual ao Requirement.Name)
	bin      string // pasta com o executável, relativa à pasta da ferramenta
	approxMB int    // tamanho aproximado do download, para a tela
	resolve  func(ctx context.Context) (toolFile, error)
}

// toolFile é o arquivo que vai ser baixado de uma ferramenta.
type toolFile struct {
	Version string
	URL     string
	SHA256  string
	Strip   string // pasta de cima do zip que some ao extrair ("" = nenhuma)
}

var portableTools = []toolSpec{
	{"git", "Git", "cmd", 53, resolveMinGit},
	{"node", "Node.js", "", 35, resolveNode},
	{"pnpm", "pnpm", "", 24, resolvePnpm},
}

func toolBinDir(t toolSpec) string { return filepath.Join(toolsRoot(), t.key, t.bin) }

// usePortableTools põe as ferramentas baixadas na frente do PATH deste processo, para o
// exec.LookPath e os comandos que o instalador roda acharem elas. Pode ser chamada várias vezes.
func usePortableTools() {
	root := toolsRoot()
	var dirs []string
	for _, t := range portableTools {
		if d := toolBinDir(t); exists(d) {
			dirs = append(dirs, d)
		}
	}
	var rest []string
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if p != "" && !isInside(p, root) {
			rest = append(rest, p)
		}
	}
	os.Setenv("PATH", strings.Join(append(dirs, rest...), string(os.PathListSeparator)))
}

/* ---------------- De onde vem cada ferramenta ---------------- */

// downloadClient não tem limite de tempo total (os zips têm dezenas de MB); o contexto cancela.
var downloadClient = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	ResponseHeaderTimeout: 30 * time.Second,
	TLSHandshakeTimeout:   15 * time.Second,
}}

type ghRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"` // "sha256:..."
	} `json:"assets"`
}

// ghAsset acha um arquivo de um release do GitHub com o sha256 publicado pelo próprio GitHub.
func ghAsset(ctx context.Context, apiURL string, match *regexp.Regexp) (ghRelease, toolFile, error) {
	var rel ghRelease
	if err := getJSON(ctx, apiURL, &rel); err != nil {
		return rel, toolFile{}, err
	}
	for _, a := range rel.Assets {
		if match.MatchString(a.Name) {
			sum, ok := strings.CutPrefix(a.Digest, "sha256:")
			if !ok || len(sum) != 64 {
				return rel, toolFile{}, fmt.Errorf("o GitHub não informou o sha256 de %s", a.Name)
			}
			return rel, toolFile{URL: a.URL, SHA256: sum}, nil
		}
	}
	return rel, toolFile{}, fmt.Errorf("o release %s não tem o arquivo esperado", rel.TagName)
}

var minGitRe = regexp.MustCompile(`^MinGit-[\d.]+-64-bit\.zip$`)

// resolveMinGit: o MinGit é o Git portátil oficial do Git for Windows, feito para apps usarem.
func resolveMinGit(ctx context.Context) (toolFile, error) {
	rel, f, err := ghAsset(ctx, "https://api.github.com/repos/git-for-windows/git/releases/latest", minGitRe)
	if err != nil {
		return f, err
	}
	f.Version = versionRe.FindString(rel.TagName)
	return f, nil
}

const nodeDist = "https://nodejs.org/dist/"

// resolveNode pega o Node LTS mais novo (22 ou mais) e o sha256 do SHASUMS256.txt oficial.
func resolveNode(ctx context.Context) (toolFile, error) {
	var index []struct {
		Version string   `json:"version"`
		LTS     any      `json:"lts"` // false ou o nome da versão LTS
		Files   []string `json:"files"`
	}
	if err := getJSON(ctx, nodeDist+"index.json", &index); err != nil {
		return toolFile{}, err
	}
	for _, v := range index {
		major, _ := strconv.Atoi(strings.SplitN(strings.TrimPrefix(v.Version, "v"), ".", 2)[0])
		if v.LTS == false || major < minNode || !contains(v.Files, "win-x64-zip") {
			continue
		}
		name := "node-" + v.Version + "-win-x64"
		sum, err := nodeChecksum(ctx, nodeDist+v.Version+"/SHASUMS256.txt", name+".zip")
		if err != nil {
			return toolFile{}, err
		}
		return toolFile{Version: strings.TrimPrefix(v.Version, "v"), URL: nodeDist + v.Version + "/" + name + ".zip", SHA256: sum, Strip: name}, nil
	}
	return toolFile{}, errors.New("não achei uma versão LTS do Node para Windows")
}

func nodeChecksum(ctx context.Context, url, file string) (string, error) {
	req, err := newRequest(ctx, url)
	if err != nil {
		return "", err
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("nodejs.org respondeu %s", res.Status)
	}
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[1] == file && len(f[0]) == 64 {
			return f[0], nil
		}
	}
	return "", fmt.Errorf("o SHASUMS256.txt do Node não tem %s", file)
}

const bycordPackageJSON = "https://raw.githubusercontent.com/barneybots/Bycord/main/package.json"

var pnpmZipRe = regexp.MustCompile(`^pnpm-win32-x64\.zip$`)

// resolvePnpm baixa a versão que o Bycord pede no packageManager (assim o pnpm não precisa se trocar).
func resolvePnpm(ctx context.Context) (toolFile, error) {
	api := "https://api.github.com/repos/pnpm/pnpm/releases/latest"
	var pkg struct {
		PackageManager string `json:"packageManager"`
	}
	if getJSON(ctx, bycordPackageJSON, &pkg) == nil {
		if v, ok := strings.CutPrefix(pkg.PackageManager, "pnpm@"); ok && versionRe.MatchString(v) {
			api = "https://api.github.com/repos/pnpm/pnpm/releases/tags/v" + versionRe.FindString(v)
		}
	}
	rel, f, err := ghAsset(ctx, api, pnpmZipRe)
	if err != nil {
		return f, err
	}
	f.Version = versionRe.FindString(rel.TagName)
	return f, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

/* ---------------- Baixar e extrair ---------------- */

// ToolsProgress é enviado para a interface pelo evento "tools:progress".
type ToolsProgress struct {
	Tool     string `json:"tool"`  // nome da ferramenta (igual ao Requirement.Name)
	Index    int    `json:"index"` // 1..Total
	Total    int    `json:"total"`
	Phase    string `json:"phase"` // "procurando", "baixando", "conferindo", "extraindo"
	Done     int64  `json:"done"`  // bytes baixados
	Size     int64  `json:"size"`
	Finished bool   `json:"finished"`
	Error    string `json:"error"`
}

// InstallTools baixa em segundo plano as ferramentas que faltam e avisa pelo evento "tools:progress".
func (a *App) InstallTools() {
	go func() {
		emit := func(p ToolsProgress) { runtime.EventsEmit(a.ctx, "tools:progress", p) }
		if !a.busy.TryLock() {
			emit(ToolsProgress{Error: "Já tem uma operação em andamento."})
			return
		}
		defer a.busy.Unlock()
		err := installMissingTools(a.context(), emit)
		if err != nil {
			emit(ToolsProgress{Error: err.Error()})
			return
		}
		emit(ToolsProgress{Finished: true})
	}()
}

// installMissingTools baixa só o que CheckRequirements não achou (ou achou velho demais).
func installMissingTools(ctx context.Context, emit func(ToolsProgress)) error {
	var missing []toolSpec
	for _, r := range CheckRequirements() {
		for _, t := range portableTools {
			if t.name == r.Name && !r.Found {
				missing = append(missing, t)
			}
		}
	}
	for i, t := range missing {
		p := ToolsProgress{Tool: t.name, Index: i + 1, Total: len(missing), Phase: "procurando"}
		emit(p)
		if err := installTool(ctx, t, func(phase string, done, size int64) {
			p.Phase, p.Done, p.Size = phase, done, size
			emit(p)
		}); err != nil {
			return fmt.Errorf("%s: %w", t.name, err)
		}
	}
	usePortableTools()
	// Se não der para mexer no PATH do usuário, não é motivo para falhar: o instalador e o
	// atualizador do Bycord acham as ferramentas sozinhos. Só o terminal fica sem elas.
	_, _ = addToolsToUserPath()
	return nil
}

// installTool baixa, confere e extrai uma ferramenta. A pasta antiga só é trocada no fim, se tudo deu certo.
func installTool(ctx context.Context, t toolSpec, progress func(phase string, done, size int64)) error {
	f, err := t.resolve(ctx)
	if err != nil {
		return fmt.Errorf("não consegui ver a versão mais nova: %w", err)
	}
	root := toolsRoot()
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	zipPath := filepath.Join(root, t.key+".zip.download")
	defer os.Remove(zipPath)

	sum, err := downloadWithProgress(ctx, f.URL, zipPath, func(done, size int64) { progress("baixando", done, size) })
	if err != nil {
		return fmt.Errorf("o download falhou: %w", err)
	}
	progress("conferindo", 0, 0)
	if !strings.EqualFold(sum, f.SHA256) {
		return fmt.Errorf("o arquivo baixado não bate com o sha256 oficial (veio %s…, esperado %s…); tente de novo", sum[:12], f.SHA256[:12])
	}

	progress("extraindo", 0, 0)
	tmp := filepath.Join(root, t.key+".new")
	os.RemoveAll(tmp)
	if err := extractZip(zipPath, tmp, f.Strip); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("não consegui extrair: %w", err)
	}
	final := filepath.Join(root, t.key)
	if err := os.RemoveAll(final); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("não consegui trocar a versão antiga em %s (está em uso?): %w", final, err)
	}
	if err := os.Rename(tmp, final); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(final, ".bycord-version"), []byte(f.Version+"\n"), 0o644)
}

// downloadWithProgress baixa url para path e devolve o sha256 do que veio.
func downloadWithProgress(ctx context.Context, url, path string, progress func(done, size int64)) (string, error) {
	req, err := newRequest(ctx, url)
	if err != nil {
		return "", err
	}
	res, err := downloadClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("resposta %s", res.Status)
	}
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	w := &progressWriter{size: res.ContentLength, report: progress}
	_, err = io.Copy(io.MultiWriter(out, h, w), res.Body)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	progress(w.done, w.done)
	return hex.EncodeToString(h.Sum(nil)), nil
}

type progressWriter struct {
	done, size int64
	last       time.Time
	report     func(done, size int64)
}

func (w *progressWriter) Write(b []byte) (int, error) {
	w.done += int64(len(b))
	if time.Since(w.last) > 120*time.Millisecond {
		w.last = time.Now()
		w.report(w.done, w.size)
	}
	return len(b), nil
}

// extractZip extrai src em dest, tirando a pasta de cima strip. Recusa caminhos que saiam de dest.
func extractZip(src, dest, strip string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if strip != "" {
			rest, ok := strings.CutPrefix(name, strip+"/")
			if !ok {
				continue
			}
			name = rest
		}
		if name == "" {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		if !isInside(target, dest) {
			return fmt.Errorf("caminho inválido no zip: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := extractFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(f *zip.File, target string) error {
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
