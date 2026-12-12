"use client";

import React, { useEffect, useId, useRef } from "react";

type Children = { children: React.ReactNode; className?: string };
const classes = (...names: (string | undefined | false)[]) =>
  names.filter(Boolean).join(" ");

export function Button({
  className,
  variant = "primary",
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "danger";
}) {
  return (
    <button
      className={classes("ot-button", `ot-button--${variant}`, className)}
      type="button"
      {...props}
    />
  );
}
export function Input({
  className,
  ...props
}: React.InputHTMLAttributes<HTMLInputElement>) {
  return <input className={classes("ot-input", className)} {...props} />;
}
export function Label({
  className,
  ...props
}: React.LabelHTMLAttributes<HTMLLabelElement>) {
  return <label className={classes("ot-label", className)} {...props} />;
}
export function Card({ children, className }: Children) {
  return <div className={classes("ot-card", className)}>{children}</div>;
}
export function Badge({ children, className }: Children) {
  return <span className={classes("ot-badge", className)}>{children}</span>;
}
export function Alert({
  children,
  className,
  tone = "info",
}: Children & { tone?: "info" | "danger" }) {
  return (
    <div
      className={classes("ot-alert", `ot-alert--${tone}`, className)}
      role={tone === "danger" ? "alert" : "status"}
    >
      {children}
    </div>
  );
}
export function Toast({
  children,
  className,
  onDismiss,
}: Children & { onDismiss?: () => void }) {
  return (
    <div className={classes("ot-toast", className)} role="status">
      <span>{children}</span>
      {onDismiss && (
        <button
          type="button"
          onClick={onDismiss}
          aria-label="Dismiss notification"
        >
          ×
        </button>
      )}
    </div>
  );
}
export function Skeleton({
  className,
  label = "Loading",
}: {
  className?: string;
  label?: string;
}) {
  return (
    <span
      className={classes("ot-skeleton", className)}
      role="status"
      aria-label={label}
    />
  );
}
export function EmptyState({
  title,
  children,
}: {
  title: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="ot-state">
      <strong>{title}</strong>
      {children && <div>{children}</div>}
    </div>
  );
}
export function ErrorState({
  title = "Something went wrong",
  children,
}: {
  title?: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="ot-state ot-state--error" role="alert">
      <strong>{title}</strong>
      {children && <div>{children}</div>}
    </div>
  );
}
export function Table({
  className,
  ...props
}: React.TableHTMLAttributes<HTMLTableElement>) {
  return (
    <div className="ot-table-wrap">
      <table className={classes("ot-table", className)} {...props} />
    </div>
  );
}
export function Dropdown({
  label,
  children,
  className,
}: Children & { label: string }) {
  return (
    <details className={classes("ot-dropdown", className)}>
      <summary>{label}</summary>
      <div className="ot-dropdown__content">{children}</div>
    </details>
  );
}
export function Dialog({
  open,
  onClose,
  title,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  children: React.ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) dialog.showModal();
    if (!open && dialog.open) dialog.close();
  }, [open]);
  return (
    <dialog
      ref={ref}
      className="ot-dialog"
      aria-labelledby={titleId}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header>
        <h2 id={titleId}>{title}</h2>
        <button type="button" onClick={onClose} aria-label="Close dialog">
          ×
        </button>
      </header>
      <div>{children}</div>
    </dialog>
  );
}
export function Header({ children, className }: Children) {
  return (
    <header className={classes("ot-header", className)}>{children}</header>
  );
}
export function Sidebar({
  children,
  className,
  label = "Sidebar",
}: Children & { label?: string }) {
  return (
    <aside className={classes("ot-sidebar", className)} aria-label={label}>
      {children}
    </aside>
  );
}
