import {
  ArrowRight,
  Box,
  Code2,
  Layers3,
  Server,
  Terminal,
} from "lucide-react";
export function Documentation() {
  return (
    <div className="docs-page">
      <header className="docs-header">
        <a className="brand" href="#top">
          <span className="brand-symbol">
            <span />
          </span>
          <span>
            open<span className="brand-emphasis">tag</span>
            <small>DEVELOPERS</small>
          </span>
        </a>
        <nav aria-label="Documentation navigation">
          <a href="#quickstart">Quick start</a>
          <a href="#architecture">Architecture</a>
          <a href="https://github.com/GetCart-Commerce/open-tag">GitHub ↗</a>
        </nav>
      </header>
      <main id="top" className="docs-main">
        <div className="eyebrow">
          <span className="eyebrow-line" /> OPEN TAG / DEVELOPER FOUNDATION
        </div>
        <h1>
          Build with
          <br />
          <em>Open Tag.</em>
        </h1>
        <p className="docs-lead">
          Everything you need to get the central platform running locally and
          start contributing.
        </p>
        <div className="docs-actions">
          <a href="#quickstart" className="hero-button">
            Get started <ArrowRight size={16} />
          </a>
          <a
            className="outline-button"
            href="https://github.com/GetCart-Commerce/open-tag"
          >
            Explore the repository ↗
          </a>
        </div>
        <div className="docs-divider" />
        <section id="quickstart" className="docs-section">
          <div>
            <div className="eyebrow muted-eyebrow">
              <span className="eyebrow-line" /> 01 / QUICK START
            </div>
            <h2>From clone to running.</h2>
            <p>
              With Docker, Docker Compose, Git and Make installed, start the
              local development environment.
            </p>
          </div>
          <div className="terminal">
            <div className="terminal-head">
              <span>
                <i />
                <i />
                <i />
              </span>
              <span>TERMINAL</span>
            </div>
            <pre>
              <code>
                <span>$</span> git clone
                https://github.com/GetCart-Commerce/open-tag.git{"\n"}
                <span>$</span> cd open-tag{"\n"}
                <span>$</span> make doctor{"\n"}
                <span>$</span> make setup{"\n"}
                <span>$</span> make dev{"\n"}
                <span>$</span> make status
              </code>
            </pre>
          </div>
        </section>
        <section id="architecture" className="docs-architecture">
          <div className="eyebrow muted-eyebrow">
            <span className="eyebrow-line" /> 02 / ARCHITECTURE
          </div>
          <h2>One platform. Clear boundaries.</h2>
          <p>
            Explore the foundation and choose where your contribution belongs.
          </p>
          <div className="docs-cards">
            <article>
              <span>
                <Layers3 size={19} />
              </span>
              <h3>Applications</h3>
              <p>
                Dashboard, administration and documentation share a consistent
                interface.
              </p>
            </article>
            <article>
              <span>
                <Server size={19} />
              </span>
              <h3>Services</h3>
              <p>
                Management, ingestion and workers run as independently
                deployable processes.
              </p>
            </article>
            <article>
              <span>
                <Box size={19} />
              </span>
              <h3>Infrastructure</h3>
              <p>
                PostgreSQL, Redis and NATS provide the local development
                foundation.
              </p>
            </article>
            <article>
              <span>
                <Code2 size={19} />
              </span>
              <h3>Contracts</h3>
              <p>
                Versioned API definitions connect the platform with external
                clients.
              </p>
            </article>
          </div>
        </section>
        <div className="docs-callout">
          <Terminal size={23} />
          <div>
            <strong>Ready to contribute?</strong>
            <p>
              Read the contribution guide for coding and testing conventions.
            </p>
          </div>
          <a href="https://github.com/GetCart-Commerce/open-tag/blob/main/CONTRIBUTING.md">
            View guide <ArrowRight size={15} />
          </a>
        </div>
      </main>
      <footer className="docs-footer">
        <span>
          © OPEN TAG <span>/</span> DEVELOPER FOUNDATION
        </span>
        <span>DOCUMENTATION · 0.1.0</span>
      </footer>
    </div>
  );
}
