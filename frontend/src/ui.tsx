import { ArrowRight, Minus, X } from "lucide-react";
import { AnimatePresence, motion } from "motion/react";
import type { ComponentProps, ReactNode } from "react";

import { api } from "./api";
import logoMark from "./assets/images/logo.png";

export const ease = [0.2, 0.8, 0.3, 1] as const;
export const quick = { duration: 0.22, ease } as const;

const drag = (value: "drag" | "no-drag") => ({ "--wails-draggable": value } as React.CSSProperties);

/* step 0 = fora do caminho de instalar (Gerenciar, Meus plugins): sem contador. */
export function TitleBar({ version, step, total }: { version: string; step: number; total: number; }) {
    return (
        <header className="titlebar" style={drag("drag")}>
            <img src={logoMark} alt="Bycord" className="titlebar-logo" />
            <span className="mono">{version}</span>
            {step > 0 && <span className="mono titlebar-step" aria-label={`Etapa ${step} de ${total}`}>{step} de {total}</span>}
            <div className="titlebar-buttons" style={drag("no-drag")}>
                <button aria-label="Minimizar" onClick={() => api.minimise()}><Minus size={14} /></button>
                <button aria-label="Fechar" className="close" onClick={() => api.quit()}><X size={14} /></button>
            </div>
        </header>
    );
}

type ButtonProps = ComponentProps<"button"> & {
    variant?: "primary" | "ghost" | "danger" | "subtle";
    arrow?: boolean;
    icon?: ReactNode;
};

export function Button({ variant = "primary", arrow, icon, children, className = "", type = "button", ...rest }: ButtonProps) {
    return (
        <button type={type} className={`btn btn-${variant} ${className}`} {...rest}>
            {icon}
            <span>{children}</span>
            {arrow && <ArrowRight className="btn-arrow" size={16} />}
        </button>
    );
}

export function Dialog({ open, tone = "warn", title, text, action, onConfirm, onCancel }: {
    open: boolean; tone?: "warn" | "danger"; title: string; text: string; action: string;
    onConfirm: () => void; onCancel: () => void;
}) {
    return (
        <AnimatePresence>
            {open && (
                <motion.div
                    className="overlay"
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.16 }}
                    onClick={onCancel}
                >
                    <motion.div
                        className="dialog"
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="dialog-title"
                        initial={{ y: 10 }}
                        animate={{ y: 0 }}
                        transition={quick}
                        onClick={e => e.stopPropagation()}
                    >
                        <h3 id="dialog-title">{title}</h3>
                        <p>{text}</p>
                        <div className="dialog-actions">
                            <Button variant="ghost" onClick={onCancel} autoFocus>Cancelar</Button>
                            <Button variant={tone === "danger" ? "danger" : "primary"} onClick={onConfirm}>{action}</Button>
                        </div>
                    </motion.div>
                </motion.div>
            )}
        </AnimatePresence>
    );
}

/* O progresso é um número grande e uma linha. */
export function ProgressLine({ value, failed }: { value: number; failed: boolean; }) {
    const pct = Math.round(value * 100);
    return (
        <div className={`progress ${failed ? "failed" : ""}`} role="progressbar" aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100}>
            <span className="progress-pct">{pct}<small>%</small></span>
            <div className="progress-line">
                <motion.span initial={false} animate={{ scaleX: value }} transition={{ duration: 0.5, ease }} />
            </div>
        </div>
    );
}

const STEP_WORD = { done: "feito", active: "agora", error: "parou", todo: "" } as const;

export function StepList({ steps, current, done, failed }: { steps: string[]; current: number; done: boolean; failed: boolean; }) {
    return (
        <ol className="steplist">
            {steps.map((label, i) => {
                const n = i + 1;
                const state = done || n < current ? "done" : n === current ? (failed ? "error" : "active") : "todo";
                return (
                    <li key={label + i} className={state} aria-current={state === "active" ? "step" : undefined}>
                        <span className="mono steplist-n">{n}</span>
                        <span>{label}</span>
                        <span className="mono steplist-state">{STEP_WORD[state]}</span>
                    </li>
                );
            })}
        </ol>
    );
}

export function Checkbox({ checked, onChange, children }: { checked: boolean; onChange: (v: boolean) => void; children: ReactNode; }) {
    return (
        <label className={`checkbox ${checked ? "on" : ""}`}>
            <input type="checkbox" checked={checked} onChange={e => onChange(e.target.checked)} />
            <span className="checkbox-box">
                <svg viewBox="0 0 16 16" width="12" height="12" aria-hidden>
                    <path d="M3 8.5l3 3 7-7" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
                </svg>
            </span>
            {children}
        </label>
    );
}
