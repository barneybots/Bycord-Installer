import { ArrowLeft, ArrowRight, Download, FolderOpen, Hammer, Plus, RefreshCw } from "lucide-react";
import { AnimatePresence, motion } from "motion/react";
import { useEffect, useRef, useState } from "react";

import { api, DiscordInstall, FolderCheck, InstallOptions, Mode, NAME_RE, OpKind, Progress, Requirement, ToolsProgress, UserPackage, UserPlugin } from "./api";
import byto from "./assets/images/byto-acenando.webp";
import bytoTrofeu from "./assets/images/byto-trofeu.webp";
import { Button, Checkbox, ProgressLine, quick, StepList } from "./ui";

const REPO_URL = "https://github.com/barneybots/Bycord";

const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/* Abre e fecha um trecho da tela sem dar um pulo no resto. */
const fold = {
    initial: { opacity: 0, height: 0 },
    animate: { opacity: 1, height: "auto" },
    exit: { opacity: 0, height: 0 },
    transition: quick,
};

function Actions({ children }: { children: React.ReactNode; }) {
    return <footer className="actions">{children}</footer>;
}

function Back({ onClick }: { onClick: () => void; }) {
    return <Button variant="ghost" icon={<ArrowLeft size={16} />} onClick={onClick}>Voltar</Button>;
}

/* mark: a pontuação do fim do título, no vermelho da assinatura. */
function Heading({ title, mark, sub, aside }: { title: string; mark?: string; sub?: React.ReactNode; aside?: React.ReactNode; }) {
    return (
        <div className="heading">
            <div>
                <h2>{title}{mark && <span className="dot">{mark}</span>}</h2>
                {sub && <p className="sub">{sub}</p>}
            </div>
            {aside}
        </div>
    );
}

function Failure({ title, children }: { title: string; children: React.ReactNode; }) {
    return (
        <div className="callout danger" role="alert">
            <div className="callout-inner">
                <strong>{title}</strong>
                <span className="selectable">{children}</span>
            </div>
        </div>
    );
}

/* ---------------- Escolher o Discord ---------------- */

const BRANCH_GLYPH: Record<string, string> = { stable: "S", ptb: "P", canary: "C", development: "D" };

/* Ícone da própria instalação do Discord; se não der para ler, mostra a letra. */
function BranchIcon({ install }: { install: DiscordInstall; }) {
    if (install.icon) return <img className="branch-icon" src={install.icon} alt="" draggable={false} />;
    return <span className="glyph" aria-hidden>{BRANCH_GLYPH[install.branch.replace(/-?phoenix$/, "")] ?? "D"}</span>;
}

function StateLabel({ install: d }: { install: DiscordInstall; }) {
    const [tone, text] = d.state === "bycord" ? ["on", "Bycord"]
        : d.state === "other" ? ["warn", capitalize(d.mod)]
            : d.state === "broken" ? ["danger", "com problema"]
                : d.state === "unsupported" ? ["", "sem suporte"]
                    : ["", "sem mod"];
    return <span className={`mono row-state ${tone}`}>{text}</span>;
}

/* Uma linha por Discord: o clássico e o Phoenix dele ficam lado a lado. */
function groupByDiscord(discords: DiscordInstall[]) {
    const groups: { name: string; classic?: DiscordInstall; phoenix?: DiscordInstall; }[] = [];
    for (const d of discords) {
        const name = d.name.replace(/ Phoenix$/, "");
        let group = groups.find(g => g.name === name);
        if (!group) groups.push(group = { name });
        group[d.runtime || "classic"] = d;
    }
    return groups;
}

function RuntimeCell({ install: d, label, on, onSelect }: { install?: DiscordInstall; label: string; on: boolean; onSelect: (b: string) => void; }) {
    if (!d) return <span className="cell" />;
    return (
        <button className="cell" disabled={!d.supported} aria-pressed={on} aria-label={d.name} onClick={() => onSelect(d.branch)}>
            <span className="pick" />
            <span className="cell-title">{label}</span>
            <span className="mono">{d.version}</span>
            <StateLabel install={d} />
        </button>
    );
}

export function ChooseDiscord({ discords, branch, onSelect, replaceOther, onReplaceOther, onRefresh, onNext }: {
    discords: DiscordInstall[] | null; branch: string; onSelect: (b: string) => void;
    replaceOther: boolean; onReplaceOther: (v: boolean) => void; onRefresh: () => void; onNext: () => void;
}) {
    const selected = discords?.find(d => d.branch === branch);
    const groups = groupByDiscord(discords ?? []);
    const anyPhoenix = groups.some(g => g.phoenix);
    const blocked = !selected?.supported || selected.state === "broken" || (selected.state === "other" && !replaceOther);

    return (
        <section className="screen">
            <Heading
                title="Onde instalar"
                mark="?"
                sub="Só o Discord que você escolher é alterado, e dá para desfazer."
                aside={
                    <button className="icon-btn" onClick={onRefresh} aria-label="Procurar de novo" title="Procurar de novo">
                        <RefreshCw size={16} className={discords === null ? "spin" : ""} />
                    </button>
                }
            />

            <div className="rows">
                {discords?.length === 0 && (
                    <div className="empty">
                        <img src={byto} alt="" className="byto" />
                        <span><strong>Nenhum Discord encontrado</strong>Instale o Discord e clique em procurar de novo.</span>
                    </div>
                )}
                {groups.map(g => (
                    <div key={g.name} className="group" role="group" aria-label={g.name}>
                        <span className="group-name"><BranchIcon install={(g.classic ?? g.phoenix)!} />{g.name}</span>
                        <RuntimeCell install={g.classic} label="Clássico" on={branch === g.classic?.branch} onSelect={onSelect} />
                        {anyPhoenix && <RuntimeCell install={g.phoenix} label="Phoenix" on={branch === g.phoenix?.branch} onSelect={onSelect} />}
                    </div>
                ))}
            </div>

            <AnimatePresence initial={false}>
                {selected?.state === "other" && (
                    <motion.div key="other" className="callout warn" {...fold}>
                        <div className="callout-inner">
                            <strong>Esse Discord já tem {selected.mod === "outro mod" ? "outro mod" : `o ${selected.mod}`}</strong>
                            <span>Só cabe um mod por Discord. Ele sai deste Discord, mas os arquivos e as configurações dele continuam no PC.</span>
                            <Checkbox checked={replaceOther} onChange={onReplaceOther}>Trocar pelo Bycord no {selected.name}</Checkbox>
                        </div>
                    </motion.div>
                )}
            </AnimatePresence>

            <Actions>
                <p className="note">Client mods violam os Termos do Discord. Use por sua conta e risco.</p>
                <Button arrow onClick={onNext} disabled={blocked}>{selected?.state === "bycord" ? "Gerenciar" : "Continuar"}</Button>
            </Actions>
        </section>
    );
}

/* ---------------- Modo ---------------- */

const MODES: { id: Mode; title: string; tag: string; points: string[]; }[] = [
    { id: "rapido", title: "Rápido", tag: "recomendado", points: ["Baixa o Bycord pronto, ~1 MB", "Não precisa de mais nada no PC", "Se atualiza sozinho"] },
    { id: "completo", title: "Completo", tag: "para quem programa", points: ["Baixa o código e compila aqui, ~500 MB", "Deixa criar seus próprios plugins", "Atualiza com git pull"] },
];

export function ChooseMode({ mode, onMode, folder, folderCheck, onChooseFolder, reqs, onRecheck, target, onBack, onNext }: {
    mode: Mode; onMode: (m: Mode) => void; folder: string; folderCheck: FolderCheck | null; onChooseFolder: () => void;
    reqs: Requirement[] | null; onRecheck: () => void; target?: DiscordInstall; onBack: () => void; onNext: () => void;
}) {
    const blocked = mode === "completo" && (!reqs || reqs.some(r => !r.found) || !folderCheck || Boolean(folderCheck.error));

    return (
        <section className="screen">
            <Heading title="Como instalar" mark="?" sub={<>No <b>{target?.name}</b>. Dá para trocar de modo depois.</>} />

            <div className="modes">
                {MODES.map(m => (
                    <button key={m.id} className="mode" aria-pressed={mode === m.id} onClick={() => onMode(m.id)}>
                        <span className="mode-top">
                            <span className="pick" />
                            <span className="mode-title">{m.title}</span>
                            <span className="mono">{m.tag}</span>
                        </span>
                        <ul className="points">{m.points.map(p => <li key={p}>{p}</li>)}</ul>
                    </button>
                ))}
            </div>

            <AnimatePresence initial={false}>
                {mode === "completo" && (
                    <motion.div key="dev" className="dev-panel" {...fold}>
                        <div className="dev-inner">
                            <div className="field">
                                <span>Pasta do código</span>
                                <code title={folder}>{folder}</code>
                                <button className="link" onClick={onChooseFolder}>Alterar</button>
                            </div>
                            {folderCheck && (
                                <p className={`folder-note ${folderCheck.error ? "bad" : ""}`}>
                                    {folderCheck.error
                                        ? `${capitalize(folderCheck.error)}.`
                                        : folderCheck.state === "bycord"
                                            ? "Essa pasta já tem o código do Bycord: vou atualizar e usar ela."
                                            : "O código vai ser baixado nessa pasta."}
                                </p>
                            )}
                            <Tools reqs={reqs} onRecheck={onRecheck} />
                        </div>
                    </motion.div>
                )}
            </AnimatePresence>

            <Actions>
                <Back onClick={onBack} />
                <Button arrow onClick={onNext} disabled={blocked}>Instalar</Button>
            </Actions>
        </section>
    );
}

/* ---------------- Antes de instalar no Phoenix ---------------- */

/* O atalho do Discord abre o clássico ou o Phoenix conforme a pessoa deixou nas configurações dele. */
function switchTip(classicHasMod: boolean) {
    return "Hoje o atalho do Discord abre o clássico. Para usar o Phoenix, troque nas configurações do Discord."
        + (classicHasMod ? " Se a troca não aparecer, desligue “Bloquear o Discord Phoenix” nas configurações do mod que está no clássico." : "");
}

export function PhoenixNotes({ target, classic, onBack, onNext }: {
    target: DiscordInstall; classic?: DiscordInstall; onBack: () => void; onNext: () => void;
}) {
    return (
        <section className="screen">
            <Heading title="Antes de instalar" mark="." sub={<>No <b>{target.name}</b>. O Bycord para o Phoenix é beta.</>} />

            <ul className="tips">
                <li><strong>Nem tudo funciona ainda.</strong> Vários plugins do clássico faltam ou funcionam só em parte no Phoenix.</li>
                <li><strong>Baixa cerca de 45 MB.</strong> Se atualiza por aqui, em Gerenciar.</li>
                <li><strong>Altera o Discord.exe do Phoenix</strong> para ele carregar o Bycord. A assinatura do arquivo deixa de valer e o antivírus pode avisar. Desinstalar desfaz.</li>
                {classic && !target.opens && <li>{switchTip(classic.state !== "clean")}</li>}
            </ul>

            <Actions>
                <Back onClick={onBack} />
                <Button arrow onClick={onNext}>Instalar</Button>
            </Actions>
        </section>
    );
}

/* ---------------- Ferramentas do modo Completo ---------------- */

const TOOL_PHASE: Record<string, string> = {
    procurando: "Procurando a versão mais nova do",
    baixando: "Baixando o",
    conferindo: "Conferindo o",
    extraindo: "Extraindo o",
};

const mb = (bytes: number) => (bytes / 1024 / 1024).toFixed(bytes < 10 * 1024 * 1024 ? 1 : 0);

function Tools({ reqs, onRecheck }: { reqs: Requirement[] | null; onRecheck: () => void; }) {
    const [progress, setProgress] = useState<ToolsProgress | null>(null);
    const [error, setError] = useState("");
    const stop = useRef<(() => void) | null>(null);
    useEffect(() => () => stop.current?.(), []);

    const missing = reqs?.filter(r => !r.found) ?? [];
    const total = missing.reduce((n, r) => n + r.sizeMB, 0);
    const running = progress !== null;

    const download = () => {
        setError("");
        setProgress({ tool: "", index: 0, total: missing.length, phase: "procurando", done: 0, size: 0, finished: false, error: "" });
        stop.current = api.installTools(p => {
            if (p.error || p.finished) {
                stop.current?.();
                stop.current = null;
                setProgress(null);
                if (p.error) setError(p.error);
                else onRecheck();
                return;
            }
            setProgress(p);
        });
    };

    const pct = progress?.phase === "baixando" && progress.size > 0 ? progress.done / progress.size : progress?.phase === "procurando" ? 0 : 1;

    const hint = "Baixa versões portáteis oficiais (conferidas por sha256) para %APPDATA%\\Bycord\\tools e põe no PATH do seu usuário, para pnpm, node e git funcionarem em qualquer terminal novo. Não precisa de administrador.";

    return (
        <div className="tools">
            {!reqs && <span className="muted">Conferindo ferramentas…</span>}
            {reqs?.map(r => (
                <span key={r.name} className={`tool ${r.found ? "ok" : "missing"}`}>
                    {r.name}
                    {r.found
                        ? <em>{r.version}{r.portable && " · portátil"}</em>
                        : <em>{r.note ? `${r.version} · ${r.note}` : "falta"}</em>}
                </span>
            ))}
            {!running && missing.length === 0 && reqs && <button className="link" onClick={onRecheck}>Conferir de novo</button>}

            <AnimatePresence initial={false} mode="wait">
                {running ? (
                    <motion.div key="baixando" className="tools-progress" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
                        <div className="tools-progress-text">
                            <span>
                                {progress.tool ? `${TOOL_PHASE[progress.phase] ?? "Preparando o"} ${progress.tool}` : "Preparando…"}
                            </span>
                            <em>
                                {progress.phase === "baixando" && progress.size > 0
                                    ? `${mb(progress.done)} / ${mb(progress.size)} MB`
                                    : progress.total > 1 && progress.index > 0 ? `${progress.index} de ${progress.total}` : ""}
                            </em>
                        </div>
                        <div className={`tools-bar ${progress.phase === "conferindo" || progress.phase === "extraindo" ? "busy" : ""}`}>
                            <motion.span animate={{ width: `${Math.round(pct * 100)}%` }} transition={{ ease: "linear", duration: 0.15 }} />
                        </div>
                    </motion.div>
                ) : missing.length > 0 ? (
                    <motion.div key="botao" className="tools-get" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
                        {error && <span className="tools-error" title={capitalize(error)}>{capitalize(error)}</span>}
                        <Button className="btn-sm" icon={<Download size={15} />} onClick={download} title={hint}>
                            {error ? "Tentar de novo" : `Baixar o que falta (~${total} MB)`}
                        </Button>
                    </motion.div>
                ) : null}
            </AnimatePresence>
        </div>
    );
}

/* ---------------- Operação (instalar, reparar, atualizar, desinstalar) ---------------- */

const OP_TITLE: Record<OpKind, string> = {
    install: "Instalando o Bycord",
    repair: "Reparando o Bycord",
    update: "Atualizando o Bycord",
    uninstall: "Removendo o Bycord",
    build: "Compilando o Bycord",
    packages: "Instalando pacotes",
};

export function Operation({ kind, options, target, onDone, onBack }: {
    kind: OpKind; options: InstallOptions; target?: DiscordInstall; onDone: () => void; onBack: () => void;
}) {
    const [progress, setProgress] = useState<Progress | null>(null);
    const [log, setLog] = useState<string[]>([]);
    const [showLog, setShowLog] = useState(false);
    const [attempt, setAttempt] = useState(0);
    const logRef = useRef<HTMLPreElement>(null);

    useEffect(() => {
        setProgress(null);
        setLog([]);
        return api.run(kind, options, p => {
            setProgress(p);
            setLog(l => [...l, p.log]);
        });
    }, [attempt]);

    useEffect(() => {
        logRef.current?.scrollTo({ top: logRef.current.scrollHeight });
    }, [log, showLog]);

    // Quando termina bem, segue sozinho para a tela final.
    useEffect(() => {
        if (!progress?.done) return;
        const t = setTimeout(onDone, 1100);
        return () => clearTimeout(t);
    }, [progress?.done]);

    const failed = Boolean(progress?.error);
    const value = progress ? (progress.done ? 1 : (progress.step - 0.5) / progress.total) : 0.02;
    // Clonar e compilar demora: avisa e deixa a última linha do log à vista.
    const slow = (kind === "install" && options.mode === "completo") || (kind === "update" && target?.install === "completo") || kind === "build" || kind === "packages";
    const lastLine = log[log.length - 1] ?? "";

    return (
        <section className="screen">
            <Heading
                title={failed ? "Algo deu errado" : progress?.done ? "Tudo certo" : OP_TITLE[kind]}
                sub={<>
                    {target?.name}
                    {kind === "install" && !target?.runtime && <> · modo {options.mode === "rapido" ? "Rápido" : "Completo"}</>}
                    {slow && !progress?.done && !failed && <> · pode levar alguns minutos</>}
                </>}
            />

            <ProgressLine value={value} failed={failed} />
            {!showLog && <StepList steps={progress?.steps ?? []} current={progress?.step ?? 0} done={Boolean(progress?.done)} failed={failed} />}
            {failed && <Failure title={`Parou em “${progress!.label}”`}>{progress!.error}</Failure>}

            <div className="log-wrap">
                <div className="log-head">
                    <button className="link" onClick={() => setShowLog(s => !s)}>{showLog ? "Esconder detalhes" : "Ver detalhes"}</button>
                    {slow && !showLog && !failed && !progress?.done && lastLine && (
                        <span className="live-line mono" title={lastLine}>{lastLine}</span>
                    )}
                </div>
                {showLog && <pre ref={logRef} className="log">{log.join("\n")}</pre>}
            </div>

            <Actions>
                {failed ? <Back onClick={onBack} /> : <span />}
                {failed
                    ? <Button icon={<RefreshCw size={15} />} onClick={() => setAttempt(a => a + 1)}>Tentar de novo</Button>
                    : <Button arrow onClick={onDone} disabled={!progress?.done}>Continuar</Button>}
            </Actions>
        </section>
    );
}

/* ---------------- Pronto ---------------- */

const DONE_TITLE: Record<OpKind, string> = {
    install: "Bycord instalado",
    repair: "Bycord reparado",
    update: "Bycord atualizado",
    uninstall: "Bycord removido",
    build: "Build pronta",
    packages: "Pacotes instalados",
};

const RELOAD = "Aperte Ctrl+R no Discord para carregar a build nova.";

function phoenixTips(kind: OpKind, opens: boolean): string[] {
    if (kind === "uninstall") return ["O Phoenix voltou a ser o original.", "Suas configurações continuam guardadas no PC, caso volte."];
    return [
        opens ? "Abra o Discord: o Bycord carrega junto com o Phoenix." : switchTip(false),
        "Se o Phoenix se atualizar e o Bycord sumir, instale de novo por aqui.",
    ];
}

function doneTips(kind: OpKind, completo: boolean, folder: string): string[] {
    if (kind === "uninstall") return ["O Discord voltou a ser o original.", "Suas configurações ficam em %APPDATA%\\Bycord, caso volte."];
    if (kind === "packages") return [RELOAD, "Ficam em src/userplugins/package.json: atualizar o Bycord não mexe neles."];
    if (kind === "build") return [RELOAD, "Plugin novo começa desligado: ligue na Central de Plugins, com o selo Seu."];
    if (kind === "update") return ["Reinicie o Discord para usar a versão nova."];
    if (completo) return [
        `O código ficou em ${folder || "sua pasta"}.`,
        "Crie seus plugins aqui, em Gerenciar e depois Meus plugins.",
        "Ele se atualiza com git pull, sozinho ou pelo Atualizar.",
    ];
    return [
        "Nas configurações do Discord, procure a seção Bycord.",
        "Ele se atualiza sozinho pelo GitHub.",
        "Se o Discord atualizar e o Bycord sumir, use Reparar aqui.",
    ];
}

export function Done({ target, kind, mode, folder, onPlugins }: {
    target?: DiscordInstall; kind: OpKind; mode: Mode; folder: string; onPlugins: () => void;
}) {
    const [openError, setOpenError] = useState("");
    const isBuild = kind === "build" || kind === "packages";
    const removed = kind === "uninstall";
    const completo = kind === "install" ? mode === "completo" : target?.install === "completo";

    return (
        <section className="screen">
            <div className="done-body">
                <div>
                    <h2>{DONE_TITLE[kind]}<span className="dot">.</span></h2>
                    <p className="sub">{removed ? "Do" : "No"} <b>{target?.name}</b>{completo && !removed && ", no modo Completo"}</p>
                </div>
                {!removed && <img src={bytoTrofeu} alt="" className="byto" />}
            </div>

            <ul className="tips">
                {(target?.runtime ? phoenixTips(kind, target.opens || target.branch === "phoenix") : doneTips(kind, completo, folder || target?.repo || "")).map(t => <li key={t}>{t}</li>)}
            </ul>

            {openError && <Failure title="Não consegui abrir o Discord">{openError}</Failure>}

            <Actions>
                <Button variant="subtle" onClick={() => api.openURL(REPO_URL)}>Código no GitHub</Button>
                <div className="actions-right">
                    {isBuild
                        ? <Button variant="ghost" onClick={onPlugins}>Meus plugins</Button>
                        : <Button variant="ghost" onClick={() => api.quit()}>Fechar</Button>}
                    {target && !removed && !isBuild && (
                        <Button arrow onClick={() => api.openDiscord(target.branch).then(err => err ? setOpenError(err) : api.quit())}>
                            Abrir o {target.name.replace(/ Phoenix$/, "")}
                        </Button>
                    )}
                </div>
            </Actions>
        </section>
    );
}

/* ---------------- Gerenciar ---------------- */

interface ManageAction { title: string; text: string; onClick: () => void; danger?: boolean; }

export function Manage({ target, onBack, onReinstall, onRepair, onUpdate, onUninstall, onPlugins }: {
    target: DiscordInstall; onBack: () => void; onReinstall: () => void;
    onRepair: () => void; onUpdate: () => void; onUninstall: () => void; onPlugins: () => void;
}) {
    const completo = target.install === "completo";
    const [openError, setOpenError] = useState("");

    const openCode = async () => {
        const err = await api.hasEditor() ? await api.openInEditor(target.branch) : await api.openFolder(target.branch);
        setOpenError(err);
    };

    const remove: ManageAction = { title: "Desinstalar", text: "Devolve o Discord ao original.", onClick: onUninstall, danger: true };
    const actions: ManageAction[] = target.runtime
        ? [
            { title: "Atualizar", text: "Baixa e aplica a versão mais nova do Bycord para o Phoenix.", onClick: onUpdate },
            { title: "Reparar", text: "Aplica de novo a versão que já foi baixada.", onClick: onRepair },
            remove,
        ]
        : completo ? [
            { title: "Meus plugins", text: "Crie e compile seus plugins.", onClick: onPlugins },
            { title: "Abrir o código", text: "No VS Code, ou na pasta.", onClick: openCode },
            { title: "Atualizar", text: "Busca o código novo e compila.", onClick: onUpdate },
            { title: "Reparar", text: "Aplica o patch de novo.", onClick: onRepair },
            { title: "Trocar de modo", text: "Volta para o modo Rápido.", onClick: onReinstall },
            remove,
        ]
        : [
            { title: "Atualizar", text: "Baixa agora a versão mais nova do Bycord.", onClick: onUpdate },
            { title: "Reparar", text: "Aplica o patch de novo depois de uma atualização do Discord.", onClick: onRepair },
            { title: "Trocar de modo", text: "Muda para o Completo, para criar seus plugins.", onClick: onReinstall },
            remove,
        ];
    const where = target.repo || target.modPath || target.path;

    return (
        <section className="screen">
            <Heading
                title={target.name}
                sub={<>Com o Bycord{target.runtime ? " beta" : target.install && <>, no modo {completo ? "Completo" : "Rápido"}</>}. <code className="selectable" title={where}>{where}</code></>}
                aside={<BranchIcon install={target} />}
            />

            <div className="rows manage">
                {actions.map(a => (
                    <button key={a.title} className={`row ${a.danger ? "danger" : ""}`} onClick={a.onClick}>
                        <span className="row-title">{a.title}</span>
                        <span className="row-sub">{a.text}</span>
                        <ArrowRight size={16} className="row-go" />
                    </button>
                ))}
            </div>

            {openError && <Failure title="Não consegui abrir">{openError}</Failure>}

            <Actions><Back onClick={onBack} /></Actions>
        </section>
    );
}

/* ---------------- Meus plugins (modo Completo) ---------------- */

export function MyPlugins({ target, onBack, onBuild, onAddPackages }: {
    target: DiscordInstall; onBack: () => void; onBuild: () => void; onAddPackages: (text: string) => void;
}) {
    const [plugins, setPlugins] = useState<UserPlugin[] | null>(null);
    const [packages, setPackages] = useState<UserPackage[] | null>(null);
    const [pkgText, setPkgText] = useState("");
    const [pkgError, setPkgError] = useState("");
    const [editor, setEditor] = useState(false);
    const [name, setName] = useState("");
    const [description, setDescription] = useState("");
    const [author, setAuthor] = useState(() => localStorage.getItem("bycord-author") ?? "");
    const [error, setError] = useState("");
    const [created, setCreated] = useState<{ name: string; file: string; } | null>(null);
    const [busy, setBusy] = useState(false);

    const load = () => api.userPlugins(target.branch)
        .then(setPlugins)
        .catch(e => { setPlugins([]); setError(String(e)); });

    useEffect(() => {
        void load();
        api.hasEditor().then(setEditor);
        api.userPackages(target.branch).then(setPackages).catch(() => setPackages([]));
    }, []);

    const addPackages = async () => {
        const text = pkgText.trim();
        if (!text) return;
        const err = await api.checkPackages(target.branch, text);
        if (err) setPkgError(capitalize(err));
        else onAddPackages(text);
    };

    const nameOk = NAME_RE.test(name);
    const nameBad = name.length > 0 && !nameOk;

    const create = async () => {
        if (!nameOk || busy) return;
        setBusy(true);
        setError("");
        try {
            const file = await api.createUserPlugin(target.branch, name, description, author);
            localStorage.setItem("bycord-author", author);
            setCreated({ name, file });
            setName("");
            setDescription("");
            await load();
            if (editor) void api.openInEditor(target.branch, file);
        } catch (e) {
            setError(capitalize(String(e)));
        } finally {
            setBusy(false);
        }
    };

    const openPlugin = async (path: string) => {
        const err = editor ? await api.openInEditor(target.branch, path) : await api.openFolder(target.branch, "userplugins");
        if (err) setError(capitalize(err));
    };

    return (
        <section className="screen">
            <Heading
                title="Meus plugins"
                sub={<>Ficam em <code className="inline-code">src/userplugins</code>: atualizar o Bycord nunca mexe neles.</>}
                aside={
                    <button className="icon-btn" onClick={() => api.openFolder(target.branch, "userplugins")} aria-label="Abrir a pasta" title="Abrir a pasta dos plugins">
                        <FolderOpen size={16} />
                    </button>
                }
            />

            <div className="plugins-grid">
                <div className="plugins-left">
                    <div className="plugin-list">
                        {plugins === null && <span className="muted">Procurando…</span>}
                        {plugins?.length === 0 && (
                            <div className="empty">
                                <img src={byto} alt="" className="byto" />
                                <span><strong>Nenhum plugin ainda</strong>Crie o primeiro ao lado: ele já vem com uma opção, um comando /barra e um aviso ao ligar.</span>
                            </div>
                        )}
                        <AnimatePresence initial={false}>
                            {plugins?.map(p => (
                                <motion.button
                                    key={p.folder}
                                    initial={{ opacity: 0 }}
                                    animate={{ opacity: 1 }}
                                    className={`row plugin-row ${created?.name === p.name ? "fresh" : ""}`}
                                    onClick={() => openPlugin(p.path)}
                                    title={editor ? "Abrir no VS Code" : "Abrir a pasta"}
                                >
                                    <span className="row-main">
                                        <span className="row-title">{p.name}</span>
                                        <code className="row-sub mono">userplugins/{p.folder}</code>
                                    </span>
                                    <ArrowRight size={16} className="row-go" />
                                </motion.button>
                            ))}
                        </AnimatePresence>
                    </div>

                    <form className="packages" onSubmit={e => { e.preventDefault(); void addPackages(); }}>
                        <div className="packages-head">
                            <strong className="new-title">Pacotes npm</strong>
                            <span className="packages-list">
                                {packages === null ? null : packages.length === 0
                                    ? <span className="muted">Nenhum ainda. Atualizar o Bycord não mexe neles.</span>
                                    : packages.map(p => (
                                        <span key={p.name} className="pkg-chip" title={`${p.name}@${p.version}`}>
                                            {p.name}<em>{p.version}</em>
                                        </span>
                                    ))}
                            </span>
                        </div>
                        <div className="packages-row">
                            <input
                                className={`input mono ${pkgError ? "bad" : ""}`}
                                value={pkgText}
                                onChange={e => { setPkgText(e.target.value); setPkgError(""); }}
                                placeholder="jszip@3.10.1 sucrase@3.35.1"
                                spellCheck={false}
                                aria-label="Pacotes para instalar"
                            />
                            <Button type="submit" className="btn-sm" variant="ghost" icon={<Plus size={14} />} disabled={!pkgText.trim()}>Adicionar</Button>
                        </div>
                        {pkgError && <span className="input-hint bad">{pkgError}</span>}
                    </form>
                </div>

                <form className="new-plugin" onSubmit={e => { e.preventDefault(); void create(); }}>
                    <strong className="new-title">Novo plugin</strong>
                    <label className="input-label">
                        Nome
                        <input
                            className={`input ${nameBad ? "bad" : ""}`}
                            value={name}
                            onChange={e => setName(e.target.value.replace(/\s/g, ""))}
                            placeholder="MeuPlugin"
                            maxLength={40}
                            spellCheck={false}
                            autoFocus
                        />
                        <span className={`input-hint ${nameBad ? "bad" : ""}`}>Letras e números, sem espaços.</span>
                    </label>
                    <label className="input-label">
                        Descrição
                        <input className="input" value={description} onChange={e => setDescription(e.target.value)} placeholder="O que ele faz" maxLength={140} />
                    </label>
                    <label className="input-label">
                        Autor
                        <input className="input" value={author} onChange={e => setAuthor(e.target.value)} placeholder="Seu nome" maxLength={40} />
                    </label>
                    <Button type="submit" icon={<Plus size={15} />} disabled={!nameOk || busy}>Criar plugin</Button>
                </form>
            </div>

            <AnimatePresence initial={false}>
                {error && (
                    <motion.div key="err" className="callout danger" {...fold}>
                        <div className="callout-inner"><span className="selectable">{error}</span></div>
                    </motion.div>
                )}
                {created && !error && (
                    <motion.div key="ok" className="callout ok" {...fold}>
                        <div className="callout-inner">
                            <strong>{created.name} criado</strong>
                            <span>
                                {editor ? "Abri o arquivo no VS Code. " : ""}Edite o <code className="inline-code">index.ts</code>, clique em Compilar e aperte Ctrl+R no Discord.
                            </span>
                        </div>
                    </motion.div>
                )}
            </AnimatePresence>

            <Actions>
                <Back onClick={onBack} />
                <div className="actions-right">
                    <span className="note">Mexeu num plugin? Compile para ele entrar no Discord.</span>
                    <Button icon={<Hammer size={15} />} onClick={onBuild} disabled={!plugins?.length}>Compilar</Button>
                </div>
            </Actions>
        </section>
    );
}
