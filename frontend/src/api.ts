// Fala com o Go quando roda dentro do instalador; no navegador usa dados de exemplo
// para dar para ver as telas sem compilar.

export type DiscordState = "clean" | "bycord" | "other" | "unsupported" | "broken";

export interface DiscordInstall {
    branch: string;
    name: string;
    path: string;
    version: string;
    state: DiscordState;
    mod: string;
    modPath: string;
    supported: boolean;
    icon: string;
    /** Com o Bycord: como foi instalado. */
    install: "rapido" | "completo" | "";
    /** No modo Completo, a pasta do código. */
    repo: string;
    /** "phoenix", ou "" no Discord clássico. */
    runtime: "phoenix" | "";
    /** Com clássico e Phoenix juntos, é este que o atalho do Discord abre. */
    opens: boolean;
}

export interface Requirement {
    name: string;
    found: boolean;
    version: string;
    link: string;
    /** Por que não serve, quando achou mas é antigo. */
    note: string;
    /** É a versão portátil baixada pelo instalador (%APPDATA%\Bycord\tools). */
    portable: boolean;
    /** Tamanho aproximado do download portátil. */
    sizeMB: number;
}

export interface ToolsProgress {
    tool: string;
    index: number;
    total: number;
    phase: "procurando" | "baixando" | "conferindo" | "extraindo" | "";
    done: number;
    size: number;
    finished: boolean;
    error: string;
}

export interface FolderCheck {
    state: "new" | "bycord" | "";
    error: string;
}

export interface UserPlugin {
    name: string;
    folder: string;
    path: string;
}

export interface UserPackage {
    name: string;
    version: string;
}

export type Mode = "rapido" | "completo";

export interface InstallOptions {
    branch: string;
    mode: Mode;
    folder: string;
    replaceOther: boolean;
    /** Só na operação "packages": o que a pessoa digitou (ex.: "jszip@3.10.1 sucrase"). */
    packages?: string;
}

export interface Progress {
    step: number;
    total: number;
    label: string;
    log: string;
    done: boolean;
    error: string;
    steps: string[];
}

export type OpKind = "install" | "repair" | "update" | "uninstall" | "build" | "packages";

type GoApp = {
    Version(): Promise<string>;
    Glass(): Promise<boolean>;
    ListDiscords(): Promise<DiscordInstall[]>;
    CheckRequirements(): Promise<Requirement[]>;
    InstallTools(): Promise<void>;
    DefaultRepoFolder(): Promise<string>;
    ChooseFolder(): Promise<string>;
    CheckFolder(folder: string): Promise<FolderCheck>;
    IsRunning(branch: string): Promise<boolean>;
    OpenDiscord(branch: string): Promise<string>;
    Install(opts: InstallOptions): Promise<void>;
    Repair(branch: string): Promise<void>;
    Update(branch: string): Promise<void>;
    Uninstall(branch: string): Promise<void>;
    Build(branch: string): Promise<void>;
    UserPlugins(branch: string): Promise<UserPlugin[]>;
    UserPackages(branch: string): Promise<UserPackage[]>;
    CheckPackages(branch: string, text: string): Promise<string>;
    AddPackages(branch: string, text: string): Promise<void>;
    CreateUserPlugin(branch: string, name: string, description: string, author: string): Promise<string>;
    HasEditor(): Promise<boolean>;
    OpenInEditor(branch: string, file: string): Promise<string>;
    OpenFolder(branch: string, which: string): Promise<string>;
    OpenURL(url: string): Promise<void>;
    Minimise(): Promise<void>;
    Quit(): Promise<void>;
};

const w = window as any;
export const inWails = Boolean(w.go?.main?.App);
const go: GoApp | null = inWails ? w.go.main.App : null;

/* ---------------- Dados de exemplo (prévia no navegador) ---------------- */

const SAMPLE_REPO = "C:\\Users\\voce\\Documents\\Bycord";

// Na prévia, ?rapido mostra o Development como instalado pelo modo Rápido.
const sampleCompleto = !location.search.includes("rapido");

const sampleOf = (d: Partial<DiscordInstall> & Pick<DiscordInstall, "branch" | "name" | "path">): DiscordInstall =>
    ({ version: "", state: "clean", mod: "", modPath: "", supported: true, icon: "", install: "", repo: "", runtime: "", opens: false, ...d });

const samplePhoenix = (branch: string, name: string, dir: string, d: Partial<DiscordInstall>) =>
    sampleOf({ branch: `${branch}-phoenix`, name: `${name} Phoenix`, path: `%LOCALAPPDATA%\\${dir}`, runtime: "phoenix", ...d });

const sample: DiscordInstall[] = [
    sampleOf({ branch: "stable", name: "Discord", path: "%LOCALAPPDATA%\\Discord", version: "1.0.9270", state: "other", mod: "Equicord", opens: true }),
    samplePhoenix("stable", "Discord", "Discord", { version: "2.0.102170" }),
    sampleOf({ branch: "ptb", name: "Discord PTB", path: "%LOCALAPPDATA%\\DiscordPTB", version: "1.0.1120" }),
    sampleOf({ branch: "canary", name: "Discord Canary", path: "%LOCALAPPDATA%\\DiscordCanary", version: "1.0.812" }),
    samplePhoenix("canary", "Discord Canary", "DiscordCanary", {
        version: "2.0.102255", state: "bycord", mod: "Bycord", install: "rapido", opens: true,
        modPath: "%LOCALAPPDATA%\\DiscordCanary\\phoenix-2.0.102255\\version.dll",
    }),
    sampleOf({
        branch: "development", name: "Discord Development", path: "%LOCALAPPDATA%\\DiscordDevelopment", version: "1.0.1039", state: "bycord", mod: "Bycord",
        modPath: sampleCompleto ? SAMPLE_REPO + "\\dist\\patcher.js" : "C:\\Users\\voce\\AppData\\Roaming\\Bycord\\dist\\patcher.js",
        install: sampleCompleto ? "completo" : "rapido", repo: sampleCompleto ? SAMPLE_REPO : "",
    }),
    sampleOf({ branch: "phoenix", name: "Phoenix avulso", path: "%LOCALAPPDATA%\\DiscordPhoenix\\app", state: "unsupported", supported: false, runtime: "phoenix" }),
];

const SOURCE_STEPS = ["Baixando o código", "Instalando dependências", "Compilando"];

function sampleSteps(kind: OpKind, opts: InstallOptions): string[] {
    const completo = kind === "install" ? opts.mode === "completo" : sampleCompleto && opts.branch === "development";
    if (opts.branch.endsWith("phoenix")) {
        if (kind === "uninstall") return ["Fechando o Discord Phoenix", "Removendo o Bycord", "Conferindo"];
        const apply = ["Fechando o Discord Phoenix", "Aplicando no Phoenix", "Conferindo"];
        return kind === "repair" ? apply : ["Baixando o Bycord", ...apply];
    }
    switch (kind) {
        case "install":
            return completo
                ? [...SOURCE_STEPS, "Fechando o Discord", "Aplicando o patch", "Conferindo"]
                : ["Fechando o Discord", "Baixando o Bycord", "Aplicando o patch", "Conferindo"];
        case "repair": return ["Fechando o Discord", "Aplicando o patch", "Conferindo"];
        case "update": return completo ? [...SOURCE_STEPS, "Concluindo"] : ["Baixando o Bycord", "Concluindo"];
        case "build": return ["Compilando", "Concluindo"];
        case "packages": return ["Instalando pacotes", "Compilando", "Concluindo"];
        case "uninstall": return ["Fechando o Discord", "Removendo o patch", "Conferindo"];
    }
}

const samplePackages: UserPackage[] = location.search.includes("sempacotes") ? [] : [{ name: "jszip", version: "3.10.1" }];

let samplePlugins: UserPlugin[] = [
    { name: "OlaMundo", folder: "olaMundo", path: SAMPLE_REPO + "\\src\\userplugins\\olaMundo" },
];

// Simula uma operação no navegador.
function fakeOp(kind: OpKind, opts: InstallOptions, onProgress: (p: Progress) => void) {
    const labels = sampleSteps(kind, opts);
    let i = 0;
    const failAt = location.search.includes("erro") ? 2 : -1; // ?erro na prévia simula uma falha
    const timer = setInterval(() => {
        i++;
        if (i === failAt + 1) {
            clearInterval(timer);
            onProgress({
                step: failAt, total: labels.length, label: labels[failAt - 1], log: "Erro: (simulado na prévia)",
                done: false, error: "Erro simulado na prévia: não consegui baixar o renderer.js (resposta 503).", steps: labels,
            });
            return;
        }
        const done = i > labels.length;
        onProgress({
            step: Math.min(i, labels.length), total: labels.length,
            label: done ? "Pronto" : labels[i - 1],
            log: done ? "Tudo certo. (prévia: nada foi alterado)" : `${labels[i - 1]}...`,
            done, error: "", steps: labels,
        });
        if (done) clearInterval(timer);
    }, 900);
    return () => clearInterval(timer);
}

const NAME_RE = /^[A-Za-z][A-Za-z0-9]{1,39}$/;
// Igual ao packageSpecRe do Go e ao PACKAGE_RE do scripts/userDeps.mjs do Bycord.
const PACKAGE_RE = /^(@[A-Za-z0-9][\w.-]*\/)?[A-Za-z0-9][\w.-]*(@[\w.^~*+-]+)?$/;

// Na prévia, ?semtudo simula um PC sem Git, Node e pnpm; ?sempnpm só sem o pnpm.
let sampleToolsInstalled = false;
const sampleMissing = (name: string) => !sampleToolsInstalled
    && (location.search.includes("semtudo") || (name === "pnpm" && location.search.includes("sempnpm")));

function sampleRequirements(): Requirement[] {
    return [
        { name: "Git", version: "2.56.1", link: "https://git-scm.com/download/win", note: "", sizeMB: 53 },
        { name: "Node.js", version: "26.14.0", link: "https://nodejs.org/", note: "", sizeMB: 35 },
        { name: "pnpm", version: "12.15.0", link: "https://pnpm.io/installation", note: "", sizeMB: 24 },
    ].map(r => ({ ...r, found: !sampleMissing(r.name), portable: sampleToolsInstalled }));
}

// Simula o download das ferramentas no navegador.
function fakeTools(onProgress: (p: ToolsProgress) => void) {
    const missing = sampleRequirements().filter(r => !r.found);
    let i = 0, mb = 0;
    const timer = setInterval(() => {
        const r = missing[i];
        if (!r) {
            clearInterval(timer);
            if (location.search.includes("erro")) {
                onProgress({ tool: "", index: 0, total: 0, phase: "", done: 0, size: 0, finished: false, error: "Node.js: o download falhou: resposta 503 (simulado na prévia)" });
                return;
            }
            sampleToolsInstalled = true;
            onProgress({ tool: "", index: 0, total: 0, phase: "", done: 0, size: 0, finished: true, error: "" });
            return;
        }
        mb += 4;
        const size = r.sizeMB * 1024 * 1024;
        const phase = mb >= r.sizeMB + 8 ? "extraindo" : mb >= r.sizeMB + 4 ? "conferindo" : "baixando";
        onProgress({ tool: r.name, index: i + 1, total: missing.length, phase, done: Math.min(mb, r.sizeMB) * 1024 * 1024, size, finished: false, error: "" });
        if (mb >= r.sizeMB + 12) { i++; mb = 0; }
    }, 120);
    return () => clearInterval(timer);
}

export const api = {
    version: () => go ? go.Version() : Promise.resolve("0.6.0"),
    /** A janela tem o fundo de vidro do Windows 11? */
    glass: () => go ? go.Glass() : Promise.resolve(location.search.includes("vidro")),
    listDiscords: () => go ? go.ListDiscords() : Promise.resolve(sample),
    checkRequirements: () => go ? go.CheckRequirements() : Promise.resolve(sampleRequirements()),
    /** Baixa as ferramentas portáteis que faltam. Devolve uma função para parar de ouvir. */
    installTools(onProgress: (p: ToolsProgress) => void) {
        if (!go) return fakeTools(onProgress);
        w.runtime.EventsOn("tools:progress", onProgress);
        void go.InstallTools();
        return () => w.runtime.EventsOff("tools:progress");
    },
    defaultRepoFolder: () => go ? go.DefaultRepoFolder() : Promise.resolve(SAMPLE_REPO),
    chooseFolder: () => go ? go.ChooseFolder() : Promise.resolve(""),
    checkFolder: (folder: string) => go ? go.CheckFolder(folder) : Promise.resolve<FolderCheck>(
        location.search.includes("pastaruim")
            ? { state: "", error: "a pasta C:\\Users\\voce\\Documents\\Bycord já tem outros arquivos e não é o código do Bycord; escolha outra pasta" }
            : { state: "new", error: "" },
    ),
    isRunning: (branch: string) => go ? go.IsRunning(branch) : Promise.resolve(branch === "canary"),
    openDiscord: (branch: string) => go ? go.OpenDiscord(branch) : Promise.resolve(""),
    openURL: (url: string) => go ? go.OpenURL(url) : void window.open(url, "_blank"),
    minimise: () => go?.Minimise(),
    quit: () => go ? go.Quit() : undefined,

    userPlugins: (branch: string) => go ? go.UserPlugins(branch) : Promise.resolve([...samplePlugins]),
    /** Cria um plugin a partir do modelo; devolve o caminho do index.ts. Rejeita com a mensagem de erro. */
    createUserPlugin(branch: string, name: string, description: string, author: string): Promise<string> {
        if (go) return go.CreateUserPlugin(branch, name, description, author);
        if (!NAME_RE.test(name)) return Promise.reject("o nome precisa ter de 2 a 40 letras ou números, começando com letra e sem espaços (ex.: MeuPlugin)");
        const folder = name[0].toLowerCase() + name.slice(1);
        if (samplePlugins.some(p => p.folder.toLowerCase() === folder.toLowerCase())) return Promise.reject(`já existe um plugin chamado ${name}; escolha outro nome`);
        samplePlugins = [...samplePlugins, { name, folder, path: `${SAMPLE_REPO}\\src\\userplugins\\${folder}` }];
        return Promise.resolve(`${SAMPLE_REPO}\\src\\userplugins\\${folder}\\index.ts`);
    },
    userPackages: (branch: string) => go ? go.UserPackages(branch) : Promise.resolve([...samplePackages]),
    /** Confere o que foi digitado; devolve a mensagem de erro ou "". */
    checkPackages(branch: string, text: string): Promise<string> {
        if (go) return go.CheckPackages(branch, text);
        const words = text.split(/\s+/).filter(w => w && !["pnpm", "npm", "yarn", "add", "i", "install"].includes(w) && !w.startsWith("-"));
        if (!words.length) return Promise.resolve("digite o nome de pelo menos um pacote (ex.: jszip@3.10.1)");
        const bad = words.find(w => !PACKAGE_RE.test(w));
        return Promise.resolve(bad ? `"${bad}" não parece o nome de um pacote (ex.: jszip ou jszip@3.10.1)` : "");
    },
    hasEditor: () => go ? go.HasEditor() : Promise.resolve(true),
    openInEditor: (branch: string, file = "") => go ? go.OpenInEditor(branch, file) : Promise.resolve(""),
    openFolder: (branch: string, which = "") => go ? go.OpenFolder(branch, which) : Promise.resolve(""),

    /** Roda uma operação e avisa o progresso. Devolve uma função para parar de ouvir. */
    run(kind: OpKind, opts: InstallOptions, onProgress: (p: Progress) => void) {
        if (!go) return fakeOp(kind, opts, onProgress);

        w.runtime.EventsOn("op:progress", onProgress);
        if (kind === "install") void go.Install(opts);
        else if (kind === "repair") void go.Repair(opts.branch);
        else if (kind === "update") void go.Update(opts.branch);
        else if (kind === "build") void go.Build(opts.branch);
        else if (kind === "packages") void go.AddPackages(opts.branch, opts.packages ?? "");
        else void go.Uninstall(opts.branch);
        return () => w.runtime.EventsOff("op:progress");
    },
};

export { NAME_RE };
