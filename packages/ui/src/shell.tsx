"use client";
import { useQuery } from "@tanstack/react-query";
import {
  Activity,
  ArrowDownRight,
  ArrowRight,
  BookOpen,
  Braces,
  CircleHelp,
  Command,
  Database,
  ExternalLink,
  Globe2,
  Layers3,
  Moon,
  PanelTop,
  Radio,
  Server,
  ShieldCheck,
  Sun,
  Workflow,
} from "lucide-react";
import { useEffect, useState } from "react";

type Status = {
  status: "healthy" | "unhealthy" | "unavailable";
  version: string | null;
  checks: Record<string, string>;
};
const checkStatus = async (): Promise<Status> => {
  const result = await fetch("/api/status", { cache: "no-store" });
  if (!result.ok) throw new Error("Status unavailable");
  return result.json() as Promise<Status>;
};

function ThemeSwitch() {
  const [dark, setDark] = useState(false);
  useEffect(() => {
    const saved = localStorage.getItem("open-tag-theme");
    const initial = saved === "dark";
    setDark(initial);
    document.documentElement.dataset.theme = initial ? "dark" : "light";
  }, []);
  function toggle() {
    const next = !dark;
    setDark(next);
    document.documentElement.dataset.theme = next ? "dark" : "light";
    localStorage.setItem("open-tag-theme", next ? "dark" : "light");
  }
  return (
    <button
      className="icon-button"
      onClick={toggle}
      aria-label={dark ? "Switch to light theme" : "Switch to dark theme"}
    >
      {dark ? <Sun size={17} /> : <Moon size={17} />}
    </button>
  );
}
function Brand() {
  return (
    <a className="brand" href="#overview" aria-label="Open Tag overview">
      <span className="brand-symbol">
        <span />
      </span>
      <span>
        open<span className="brand-emphasis">tag</span>
        <small>PLATFORM</small>
      </span>
    </a>
  );
}
function NavLink({
  href,
  icon,
  children,
  active = false,
}: {
  href: string;
  icon: React.ReactNode;
  children: React.ReactNode;
  active?: boolean;
}) {
  return (
    <a
      className={`nav-link${active ? " active" : ""}`}
      href={href}
      aria-current={active ? "page" : undefined}
    >
      {icon}
      <span>{children}</span>
      {active && <span className="nav-dot" />}
    </a>
  );
}

export function AppShell({
  mode,
  docsUrl,
}: {
  mode: "dashboard" | "admin";
  docsUrl: string;
}) {
  const { data, isLoading, dataUpdatedAt, isError } = useQuery({
    queryKey: ["management-api-health"],
    queryFn: checkStatus,
    refetchInterval: 15_000,
  });
  const status = isError ? "unavailable" : data?.status;
  const healthy = status === "healthy";
  const statusLabel = isLoading
    ? "Checking connection"
    : healthy
      ? "Operational"
      : status === "unhealthy"
        ? "Needs attention"
        : "Unavailable";
  const isAdmin = mode === "admin";
  return (
    <div className="app-frame" id="overview">
      <aside className="sidebar" aria-label="Main navigation">
        <Brand />
        <div className="workspace">
          <span className="workspace-icon">
            <Layers3 size={17} />
          </span>
          <span>
            <strong>Open Tag</strong>
            <small>{isAdmin ? "Administration" : "Workspace"}</small>
          </span>
          <span className="workspace-switch">⌄</span>
        </div>
        <div className="nav-heading">
          WORKSPACE <span>01</span>
        </div>
        <nav className="navigation" aria-label="Workspace">
          <NavLink href="#overview" icon={<PanelTop size={17} />} active>
            Overview
          </NavLink>
          <NavLink href="#status" icon={<Activity size={17} />}>
            System status
          </NavLink>
          <NavLink href="#getting-started" icon={<Workflow size={17} />}>
            Getting started
          </NavLink>
        </nav>
        <div className="nav-heading nav-heading-second">
          RESOURCES <span>02</span>
        </div>
        <nav className="navigation" aria-label="Resources">
          <NavLink href={docsUrl} icon={<BookOpen size={17} />}>
            Documentation
          </NavLink>
          <NavLink
            href="https://github.com/GetCart-Commerce/open-tag"
            icon={<Braces size={17} />}
          >
            Repository
          </NavLink>
        </nav>
        <div className="sidebar-bottom">
          <div className="help-mark">
            <CircleHelp size={17} />
          </div>
          <div>
            <strong>Building with Open Tag?</strong>
            <span>Start with the docs.</span>
          </div>
          <a href={docsUrl} aria-label="Open developer documentation">
            <ArrowRight size={15} />
          </a>
        </div>
      </aside>
      <div className="main-area">
        <header className="topbar">
          <div className="breadcrumbs">
            <span>{isAdmin ? "Administration" : "Workspace"}</span>
            <span className="crumb-separator">/</span>
            <strong>Overview</strong>
          </div>
          <div className="top-actions">
            <span className="env-chip">
              <span /> DEVELOPMENT
            </span>
            <span className="top-divider" />
            <ThemeSwitch />
            <a
              className="avatar"
              href="https://github.com/GetCart-Commerce/open-tag"
              aria-label="Open GitHub repository"
            >
              OT
            </a>
          </div>
        </header>
        <main className="content">
          <div className="page-intro">
            <div>
              <div className="eyebrow">
                <span className="eyebrow-line" />{" "}
                {isAdmin ? "PLATFORM ADMINISTRATION" : "YOUR WORKSPACE"}
              </div>
              <h1>
                {isAdmin ? "Platform overview" : "Everything in its place."}
              </h1>
              <p>
                {isAdmin
                  ? "A clear view of the foundation running your platform."
                  : "Your central space for managing the things that matter."}
              </p>
            </div>
            <a className="outline-button" href={docsUrl}>
              <BookOpen size={16} /> View documentation <ArrowRight size={15} />
            </a>
          </div>
          <section className="hero-card" aria-labelledby="welcome-title">
            <div className="hero-grid" aria-hidden="true" />
            <div className="hero-copy">
              <span className="hero-kicker">
                <span /> THE FOUNDATION IS READY
              </span>
              <h2 id="welcome-title">
                A better way to
                <br />
                <em>stay connected.</em>
              </h2>
              <p>
                Open Tag brings your tracking infrastructure together in one
                place. Start here, then build the experience around your
                network.
              </p>
              <a href="#getting-started" className="hero-button">
                Explore the foundation <ArrowRight size={16} />
              </a>
            </div>
            <div className="orbit-art" aria-hidden="true">
              <div className="orbit orbit-one" />
              <div className="orbit orbit-two" />
              <div className="orbit orbit-three" />
              <div className="orbit-cross cross-one" />
              <div className="orbit-cross cross-two" />
              <div className="orbit-dot dot-one" />
              <div className="orbit-dot dot-two" />
              <div className="orbit-dot dot-three" />
              <div className="art-center">
                <Radio size={29} strokeWidth={1.4} />
              </div>
              <span className="art-label">
                CENTRAL PLATFORM
                <br />
                <b>CONNECTED BY DESIGN</b>
              </span>
            </div>
            <div className="hero-footer">
              <span>OPEN TAG / PLATFORM</span>
              <span>01 — FOUNDATION</span>
            </div>
          </section>
          <div className="section-head" id="status">
            <div>
              <div className="eyebrow muted-eyebrow">
                <span className="eyebrow-line" /> LIVE STATUS
              </div>
              <h2>Platform health</h2>
              <p>A live view of your management service.</p>
            </div>
            <span className="refresh-label">
              <Activity size={14} />{" "}
              {dataUpdatedAt
                ? `Updated ${new Date(dataUpdatedAt).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`
                : "Checking status"}
            </span>
          </div>
          <div className="status-grid">
            <article className="status-card">
              <div className="card-top">
                <span className="card-icon">
                  <Server size={18} />
                </span>
                <ArrowDownRight className="corner-icon" size={16} />
              </div>
              <span className="card-label">MANAGEMENT API</span>
              <div className="status-line" role="status" aria-live="polite">
                <span
                  className={`status-dot ${healthy ? "good" : isLoading ? "loading" : "bad"}`}
                />
                <strong>{statusLabel}</strong>
              </div>
              <p>
                {healthy
                  ? "Ready to receive requests"
                  : isLoading
                    ? "Checking the service"
                    : "Check the service and its dependencies"}
              </p>
            </article>
            <article className="status-card">
              <div className="card-top">
                <span className="card-icon lavender">
                  <Database size={18} />
                </span>
                <span className="card-index">01 / CORE</span>
              </div>
              <span className="card-label">DEPENDENCIES</span>
              <strong className="card-value">
                {data && Object.keys(data.checks).length
                  ? `${Object.values(data.checks).filter((v) => v === "healthy").length} / ${Object.keys(data.checks).length}`
                  : "—"}
              </strong>
              <p>
                {data && Object.keys(data.checks).length
                  ? "Services reporting healthy"
                  : "No dependency details available"}
              </p>
            </article>
            <article className="status-card">
              <div className="card-top">
                <span className="card-icon peach">
                  <Command size={18} />
                </span>
                <span className="card-index">02 / BUILD</span>
              </div>
              <span className="card-label">SERVICE VERSION</span>
              <strong className="card-value">{data?.version || "—"}</strong>
              <p>
                {data?.version
                  ? "Management API release"
                  : "Waiting for service information"}
              </p>
            </article>
          </div>
          <section className="next-section" id="getting-started">
            <div className="next-copy">
              <div className="eyebrow muted-eyebrow">
                <span className="eyebrow-line" /> WHAT’S NEXT
              </div>
              <h2>Made to build on.</h2>
              <p>
                The essentials are in place. Explore the project and start
                developing your next feature.
              </p>
              <a href={docsUrl} className="text-link">
                Read the documentation <ArrowRight size={15} />
              </a>
            </div>
            <div className="next-list">
              <a href={docsUrl}>
                <span className="next-icon">
                  <BookOpen size={17} />
                </span>
                <span>
                  <strong>Developer guide</strong>
                  <small>Set up your local environment</small>
                </span>
                <ArrowRight size={17} />
              </a>
              <a href="https://github.com/GetCart-Commerce/open-tag">
                <span className="next-icon purple">
                  <Braces size={17} />
                </span>
                <span>
                  <strong>Explore the repository</strong>
                  <small>Architecture, code and contributions</small>
                </span>
                <ExternalLink size={15} />
              </a>
            </div>
          </section>
          <footer className="footer">
            <span>
              <span className="footer-mark">●</span> OPEN TAG{" "}
              <span className="footer-separator">/</span> BUILT FOR WHAT’S NEXT
            </span>
            <span>
              <ShieldCheck size={14} />{" "}
              {isAdmin ? "ADMINISTRATION" : "CENTRAL PLATFORM"}{" "}
              <Globe2 size={14} />
            </span>
          </footer>
        </main>
      </div>
    </div>
  );
}
