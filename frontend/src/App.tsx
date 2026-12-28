import { AnimatePresence, MotionConfig, motion } from "motion/react";
import { useEffect, useRef, useState } from "react";

import { api, DiscordInstall, FolderCheck, inWails, InstallOptions, Mode, OpKind, Requirement } from "./api";
import { ChooseDiscord, ChooseMode, Done, Manage, MyPlugins, Operation, PhoenixNotes } from "./screens";
import { Dialog, quick, TitleBar } from "./ui";

type Screen = "discord" | "modo" | "operacao" | "pronto" | "gerenciar" | "plugins";

const ORDER: Screen[] = ["discord", "modo", "operacao", "pronto"];
const TOTAL_STEPS = 3; // escolher o Discord, escolher o modo, instalar

interface Confirm {
    tone: "warn" | "danger";
    title: string;
    text: string;
    action: string;
    onConfirm: () => void;
}

// Só na prévia no navegador: ?tela=plugins abre direto numa tela, ?completo escolhe o modo Completo
// ?branch=stable-phoenix escolhe um Discord, ?op=build mostra o fim de uma operação e ?vidro liga o fundo translúcido, para conferir o visual sem clicar em tudo.
const preview = inWails ? null : new URLSearchParams(location.search);
const previewScreen = (preview?.get("tela") ?? null) as Screen | null;

export default function App() {
    const [screen, setScreenRaw] = useState<Screen>(previewScreen ?? "discord");
    const [direction, setDirection] = useState(1);
    const [version, setVersion] = useState("");
    const [glass, setGlass] = useState(false);
    const [discords, setDiscords] = useState<DiscordInstall[] | null>(null);
    const [branch, setBranch] = useState(preview?.get("branch") ?? (previewScreen === "gerenciar" || previewScreen === "plugins" || preview?.has("op") ? "development" : ""));
    const [replaceOther, setReplaceOther] = useState(false);
    const [mode, setMode] = useState<Mode>(preview?.has("completo") ? "completo" : "rapido");
    const [folder, setFolder] = useState("");
    const [reqs, setReqs] = useState<Requirement[] | null>(null);
    const [folderCheck, setFolderCheck] = useState<FolderCheck | null>(null);
    const [op, setOp] = useState<OpKind>((preview?.get("op") as OpKind | null) ?? "install");
    const [confirm, setConfirm] = useState<Confirm | null>(null);
    const lastConfirm = useRef<Confirm | null>(null);
    if (confirm) lastConfirm.current = confirm;

    const selected = discords?.find(d => d.branch === branch);
    const [packages, setPackages] = useState("");
    const phoenix = selected?.runtime === "phoenix";
    // No Phoenix só existe o modo Rápido: o Bycord dele é uma DLL pronta.
    const options: InstallOptions = { branch, mode: phoenix ? "rapido" : mode, folder, replaceOther, packages };

    const position = (s: Screen) => s === "gerenciar" ? 0.5 : s === "plugins" ? 0.6 : ORDER.indexOf(s);
    const setScreen = (next: Screen) => {
        setDirection(position(next) >= position(screen) ? 1 : -1);
        setScreenRaw(next);
    };

    const refresh = () => {
        setDiscords(null);
        api.listDiscords().then(found => {
            setTimeout(() => setDiscords(found), 250);
            setBranch(current => {
                if (found.some(d => d.branch === current && d.supported)) return current;
                return (found.find(d => d.supported && d.state === "clean" && !d.runtime) ?? found.find(d => d.supported))?.branch ?? "";
            });
        });
    };

    useEffect(() => {
        api.version().then(setVersion);
        api.glass().then(setGlass);
        api.defaultRepoFolder().then(setFolder);
        refresh();
    }, []);

    useEffect(() => {
        if (mode === "completo" && !reqs) api.checkRequirements().then(setReqs);
    }, [mode]);

    // Confere a pasta do código sempre que ela muda (ou ao voltar para a tela de modo).
    useEffect(() => {
        if (mode !== "completo" || screen !== "modo" || !folder) return;
        setFolderCheck(null);
        api.checkFolder(folder).then(setFolderCheck);
    }, [mode, folder, screen]);

    // Antes de mexer no Discord, avisa se ele está aberto (vai ser fechado).
    const startOp = async (kind: OpKind) => {
        const go = () => { setConfirm(null); setOp(kind); setScreen("operacao"); };
        const touchesDiscord = (kind !== "update" || phoenix) && kind !== "build" && kind !== "packages";
        if (touchesDiscord && selected && await api.isRunning(branch)) {
            setConfirm({
                tone: "warn",
                title: `O ${selected.name} está aberto`,
                text: "Ele vai ser fechado para continuar. Se estiver numa call, termine antes.",
                action: "Fechar e continuar",
                onConfirm: go,
            });
            return;
        }
        go();
    };

    // Só instalar tem etapas; reparar, atualizar e o resto saem do Gerenciar.
    const installing = screen === "discord" || screen === "modo" || ((screen === "operacao" || screen === "pronto") && op === "install");
    const step = installing ? Math.min(ORDER.indexOf(screen) + 1, TOTAL_STEPS) : 0;
    const shown = confirm ?? lastConfirm.current;

    return (
        <MotionConfig reducedMotion="user">
            <div className={`window ${glass ? "glass" : ""}`}>
                <TitleBar version={version} step={step} total={TOTAL_STEPS} />

                <main className="stage">
                    <AnimatePresence mode="wait" custom={direction} initial={false}>
                        <motion.div
                            key={screen}
                            className="stage-inner"
                            custom={direction}
                            initial={{ opacity: 0, x: direction * 16 }}
                            animate={{ opacity: 1, x: 0 }}
                            exit={{ opacity: 0, transition: { duration: 0.1 } }}
                            transition={quick}
                        >
                            {screen === "discord" && (
                                <ChooseDiscord
                                    discords={discords}
                                    branch={branch}
                                    onSelect={b => { setBranch(b); setReplaceOther(false); }}
                                    replaceOther={replaceOther}
                                    onReplaceOther={setReplaceOther}
                                    onRefresh={refresh}
                                    onNext={() => setScreen(selected?.state === "bycord" ? "gerenciar" : "modo")}
                                />
                            )}

                            {screen === "modo" && phoenix && selected && (
                                <PhoenixNotes
                                    target={selected}
                                    classic={discords?.find(d => !d.runtime && d.path === selected.path)}
                                    onBack={() => setScreen("discord")}
                                    onNext={() => startOp("install")}
                                />
                            )}

                            {screen === "modo" && !phoenix && (
                                <ChooseMode
                                    mode={mode}
                                    onMode={setMode}
                                    folder={folder}
                                    folderCheck={folderCheck}
                                    onChooseFolder={() => api.chooseFolder().then(f => f && setFolder(f))}
                                    reqs={reqs}
                                    onRecheck={() => { setReqs(null); api.checkRequirements().then(setReqs); }}
                                    target={selected}
                                    onBack={() => setScreen("discord")}
                                    onNext={() => startOp("install")}
                                />
                            )}

                            {screen === "operacao" && (
                                <Operation
                                    kind={op}
                                    options={options}
                                    target={selected}
                                    onDone={() => { refresh(); setScreen("pronto"); }}
                                    onBack={() => { refresh(); setScreen(op === "install" ? "modo" : op === "build" || op === "packages" ? "plugins" : "gerenciar"); }}
                                />
                            )}

                            {screen === "pronto" && <Done target={selected} kind={op} mode={options.mode} folder={folder} onPlugins={() => setScreen("plugins")} />}

                            {screen === "gerenciar" && selected && (
                                <Manage
                                    target={selected}
                                    onBack={() => setScreen("discord")}
                                    onReinstall={() => { setMode(selected.install === "completo" ? "rapido" : "completo"); setScreen("modo"); }}
                                    onRepair={() => startOp("repair")}
                                    onUpdate={() => startOp("update")}
                                    onPlugins={() => setScreen("plugins")}
                                    onUninstall={() => setConfirm({
                                        tone: "danger",
                                        title: `Remover o Bycord do ${selected.name}?`,
                                        text: `O Discord volta ao original. Suas configurações ficam guardadas ${phoenix ? "no PC" : "em %APPDATA%\\Bycord"}, caso queira voltar.`,
                                        action: "Desinstalar",
                                        onConfirm: () => { setConfirm(null); void startOp("uninstall"); },
                                    })}
                                />
                            )}

                            {screen === "plugins" && selected && (
                                <MyPlugins
                                    target={selected}
                                    onBack={() => setScreen("gerenciar")}
                                    onBuild={() => startOp("build")}
                                    onAddPackages={text => { setPackages(text); void startOp("packages"); }}
                                />
                            )}
                        </motion.div>
                    </AnimatePresence>
                </main>

                {!inWails && <span className="preview-tag">prévia no navegador</span>}

                <Dialog
                    open={Boolean(confirm)}
                    tone={shown?.tone}
                    title={shown?.title ?? ""}
                    text={shown?.text ?? ""}
                    action={shown?.action ?? ""}
                    onConfirm={() => confirm?.onConfirm()}
                    onCancel={() => setConfirm(null)}
                />
            </div>
        </MotionConfig>
    );
}
