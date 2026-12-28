# Bycord Installer

Instalador do [Bycord](https://github.com/barneybots/Bycord), um client mod gratuito baseado no Vencord.

> Funciona no Discord clássico e no **Discord Phoenix** (beta). No clássico, os dois modos funcionam: **Rápido** (build pronta) e **Completo** (código no seu PC, com plugins próprios).

## O que ele faz no seu PC

- No modo Rápido, baixa `patcher.js`, `preload.js`, `renderer.js` e `renderer.css` do release `devbuild` para `%APPDATA%\Bycord\dist`.
- No modo Completo, clona o código na pasta que você escolher e compila ali (`<pasta>\dist`).
- Na versão mais nova do Discord escolhido (`app-*\resources`), guarda o `app.asar` original como `_app.asar` e cria um `app.asar` pequeno que carrega o Bycord.
- Fecha só o Discord escolhido, e só depois de perguntar.
- Se o Discord já tiver outro mod (Vencord, Equicord…), só troca depois de você marcar a confirmação. O `_app.asar` original é mantido.
- Desinstalar devolve o `app.asar` original. As configurações ficam em `%APPDATA%\Bycord`.
- No **Discord Phoenix** (beta), baixa `bycord-phoenix.dll` para `%APPDATA%\Bycord\phoenix`, confere o sha256 e copia para a pasta `phoenix-*` mais nova como `version.dll`. Também liga um bit do `DependentLoadFlags` no `Discord.exe` de lá, para o Windows carregar DLLs dessa pasta. Isso invalida a assinatura digital do arquivo. O valor original fica em `equicord-loadcfg.bak`, e desinstalar devolve o arquivo como era. O Discord clássico, que mora ao lado, não é fechado nem alterado.

## Modos

- **Rápido:** baixa só o Bycord pronto (~1 MB) dos releases do GitHub. Não precisa de mais nada.
- **Completo:** clona o repositório (`git clone --filter=blob:none`), roda `pnpm install` e `pnpm build` no seu PC e aponta o Discord para `<pasta>\dist\patcher.js`. Precisa de Git, Node 22+ e pnpm: se faltar algum, o botão **Baixar o que falta** baixa versões portáteis oficiais (MinGit do Git for Windows, Node LTS do nodejs.org e o pnpm da versão que o Bycord pede), confere o sha256 de cada zip e guarda em `%APPDATA%\Bycord\tools`, sem instalador nem administrador. As pastas entram no começo do PATH do usuário (`HKCU\Environment`, nunca o do sistema), então `pnpm add ...` funciona direto em qualquer terminal aberto depois do download (um terminal ou VS Code que já estava aberto precisa ser reaberto). O instalador e o atualizador de dentro do Discord também procuram nessa pasta, então funcionam mesmo se o PATH não for alterado. Se a pasta já tiver o código do Bycord, ele é atualizado e reaproveitado; uma pasta com outros arquivos é recusada.
  - **Atualizar** faz `git pull`, `pnpm install` e `pnpm build`. O atualizador de dentro do Discord também funciona (ele faz `git pull` e compila).
  - **Meus plugins** cria plugins em `src/userplugins/<nome>/index.ts` a partir de um modelo (opção, comando `/nome` e aviso ao ligar). O git ignora essa pasta, então atualizar nunca apaga seus plugins. Depois de editar, **Compilar** e Ctrl+R no Discord; o plugin aparece na Central de Plugins com o selo "Seu", desligado.
  - **Abrir o código** abre no VS Code (ou Cursor), se estiver instalado; senão, abre a pasta.
  - **Pacotes npm** (em Meus plugins) instala pacotes para os seus plugins, como `jszip@3.10.1 sucrase@3.35.1` (dá para colar o comando `pnpm add -w ...` inteiro). Eles ficam em `src/userplugins/package.json`, com `node_modules` e lockfile próprios, fora dos arquivos do Bycord. Quem rodar `pnpm add -w` na raiz também não perde nada: antes do `git pull`, o Bycord (`scripts/userDeps.mjs prepare`) passa esses pacotes para `src/userplugins` e devolve o `package.json` e o `pnpm-lock.yaml` da raiz ao original, então a atualização nunca trava.

## Desenvolvimento

Feito com [Wails](https://wails.io) (Go + React/TypeScript), animações com [Motion](https://motion.dev), ícones [Lucide](https://lucide.dev) e fontes [Space Grotesk](https://github.com/floriankarsten/space-grotesk) e [Geist Mono](https://vercel.com/font).

```sh
wails dev     # abre o instalador com recarga automática
wails build   # gera build/bin/Bycord-Installer.exe
go test ./... # testes (a detecção só lê arquivos)
BYCORD_E2E=1 go test -run TestCompletoDeVerdade ./...  # clona e compila de verdade numa pasta temporária (sem mexer no Discord)
BYCORD_E2E=1 go test -run TestFerramentasDeVerdade ./...  # baixa Git, Node e pnpm portáteis numa pasta temporária, com o PATH limpo, e compila só com eles
BYCORD_TEST_REPO=<clone compilado> BYCORD_TEST_DEV=<outro clone do mesmo origin> go test -run TestPacotesDeVerdade ./...  # pnpm add -w + atualização que muda o package.json
BYCORD_TEST_PHOENIX=<cópia da pasta phoenix-*> BYCORD_PHOENIX_DLL=<dll> go test -run TestPhoenixCopiaDeVerdade ./...  # instala e remove numa cópia do Phoenix
```

Com `BYCORD_PHOENIX_DLL=<dll>` no ambiente, o instalador usa uma build local do Bycord para o Phoenix em vez de baixar.

Para ver só as telas no navegador, sem o Go: `cd frontend && npm run dev`. Nesse caso o instalador usa dados de exemplo; `?tela=plugins`, `?tela=gerenciar`, `?completo`, `?branch=stable-phoenix`, `?op=build`, `?erro`, `?rapido`, `?pastaruim`, `?sempnpm` e `?semtudo` abrem estados específicos.

## Créditos

A parte que encontra e altera o Discord segue o [instalador oficial do Vencord](https://github.com/Vencord/Installer) (GPL-3.0). A parte do Discord Phoenix segue o [Equilotl](https://github.com/Equicord/Equilotl) (GPL-3.0-or-later).

## Licença

GPL-3.0-or-later.
