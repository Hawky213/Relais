import { useState, useEffect, useRef, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowDown,
  ArrowUp,
  ArrowUpRight,
  ArrowLeft,
  Box,
  Check,
  ChevronDown,
  ChevronRight,
  CircleHelp,
  Clock3,
  Cloud,
  CloudCheck,
  CodeXml,
  Database,
  Ellipsis,
  FileCode2,
  Folder,
  FolderGit2,
  FolderOpen,
  GitBranch,
  GitCommitHorizontal,
  History,
  Layers,
  LayoutGrid,
  List,
  LoaderCircle,
  Monitor,
  Orbit,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Settings,
  SlidersHorizontal,
  Star,
  Terminal,
  Trash2,
  TriangleAlert,
  X,
  PanelLeft,
  Download,
} from "lucide-react";
import { RelayArt } from "./art";
import { Rule } from "./Rule";
import "./style.css";

type Version = { ID: string; Title: string; Date: string; Device: string };
type Project = {
  Name: string;
  Path: string;
  Remote: string;
  Head: string;
  Branch: string;
  Problem: string;
  Example: boolean;
  Star: boolean;
  Ahead: number;
  Behind: number;
  Checked: number;
  Files: { Kind: string; File: string }[] | null;
  Log: Version[] | null;
};
type Data = {
  Projects: Project[] | null;
  Device: string;
  Git: string;
  Error: string;
  Folder?: string;
  SuggestedRemote?: string;
};
type Payload = { Path?: string; Value?: string; URL?: string };
const token = location.hash.slice(1) || sessionStorage.relais;
sessionStorage.relais = token;
history.replaceState(null, "", location.pathname);
async function api(action: string, args: Payload = {}) {
  const response = await fetch("/api", {
    method: "POST",
    headers: { "X-Relais": token, "Content-Type": "application/json" },
    body: JSON.stringify({ Action: action, ...args }),
  });
  if (!response.ok) throw Error();
  return (await response.json()) as Data;
}
function status(p: Project) {
  if (p.Problem) return "Indisponible";
  if (!p.Remote) return "Local";
  if (p.Ahead && p.Behind) return "Divergence";
  if (p.Files?.length || p.Ahead) return "À envoyer";
  if (p.Behind) return "À récupérer";
  return p.Checked && p.Head ? "À jour" : "À vérifier";
}
const statuses = [
  "À jour",
  "À envoyer",
  "À récupérer",
  "Local",
  "À vérifier",
  "Divergence",
  "Indisponible",
];
function Badge({ p }: { p: Project }) {
  return (
    <span className={"badge s" + statuses.indexOf(status(p))}>
      <i />
      {status(p)}
    </span>
  );
}
function Icon({ p }: { p: Project }) {
  const n = p.Name.toLowerCase();
  const i = n.includes("orbit")
    ? 0
    : n.includes("api")
      ? 1
      : n.includes("ui")
        ? 2
        : n.includes("cli")
          ? 3
          : [...n].reduce((a, b) => a + b.charCodeAt(0), 0) % 6;
  const Glyph = [Orbit, Database, Layers, Terminal, Box, CodeXml][i];
  return (
    <span className={"glyph g" + i}>
      <Glyph size={22} />
    </span>
  );
}
function ago(t: string) {
  const d = Math.max(0, (Date.now() - Date.parse(t)) / 60000);
  return d < 1
    ? "À l’instant"
    : d < 60
      ? "Il y a " + Math.floor(d) + " min"
      : d < 1440
        ? "Il y a " + Math.floor(d / 60) + " h"
        : new Date(t).toLocaleDateString("fr-FR");
}
function Modal({
  title,
  close,
  children,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    ref.current?.showModal();
  }, []);
  return (
    <dialog
      ref={ref}
      onCancel={(e) => {
        e.preventDefault();
        close();
      }}
      onClick={(e) => {
        if (e.target === ref.current) close();
      }}
    >
      <section>
        <header>
          <h2>{title}</h2>
          <button aria-label="Fermer" className="icon flat" onClick={close}>
            <X />
          </button>
        </header>
        {children}
      </section>
    </dialog>
  );
}
const titles: Record<string, string> = {
  add: "Ajouter un projet",
  commit: "Enregistrer une version",
  push: "Envoyer les modifications",
  pull: "Récupérer les versions",
  restore: "Restaurer une version",
  remove: "Retirer de la liste",
  settings: "Paramètres",
  connect: "Relier à GitHub",
  demo: "Essayer Relais",
  guide: "Guide de démarrage",
  info: "Détails du projet",
};
const messages: Record<string, string> = {
  refresh: "Vérification terminée",
  commit: "Version enregistrée sur ce PC",
  push: "Envoi confirmé par le dépôt",
  pull: "Récupération terminée",
  restore: "Version restaurée sur ce PC",
  remove: "Projet retiré de la liste",
  settings: "Nom enregistré",
  add: "Projet ajouté",
  clone: "Projet récupéré",
  connect: "Dépôt relié",
  demo: "Exemples locaux prêts",
};
function App() {
  const [data, setData] = useState<Data>({
    Projects: [],
    Device: "",
    Git: "",
    Error: "",
  });
  const [page, setPage] = useState("Mes projets"),
    [search, setSearch] = useState(""),
    [filter, setFilter] = useState(""),
    [grid, setGrid] = useState(localStorage.layout === "grid");
  const [modal, setModal] = useState(""),
    [path, setPath] = useState(""),
    [version, setVersion] = useState<Version>();
  const [folder, setFolder] = useState(""),
    [url, setUrl] = useState(""),
    [value, setValue] = useState(""),
    [clone, setClone] = useState(false),
    [consent, setConsent] = useState(false);
  const [busy, setBusy] = useState("start"),
    [error, setError] = useState(""),
    [toast, setToast] = useState(""),
    [menu, setMenu] = useState(false);
  const sequence = useRef(0),
    locked = useRef(false),
    timer = useRef<number>(0),
    searchRef = useRef<HTMLInputElement>(null);
  const all = data.Projects || [],
    projects = all.filter((p) => page !== "Favoris" || p.Star);
  const visible = projects.filter(
    (p) =>
      p.Name.toLowerCase().includes(search.trim().toLowerCase()) &&
      (!filter || status(p) === filter),
  );
  const historyPage = page === "Historique";
  const selected = all.find((p) => p.Path === path);
  const dirty = all.some((p) => p.Ahead || p.Files?.length);
  function open(type: string, p?: Project, v?: Version) {
    if (busy) return;
    setModal(type);
    setPath(p?.Path || "");
    setVersion(v);
    setError("");
    setFolder("");
    setUrl(
      type === "connect" && p?.Name === "Relais"
        ? data.SuggestedRemote || ""
        : "",
    );
    setClone(false);
    setConsent(false);
    setValue(type === "settings" ? data.Device : "");
    setMenu(false);
  }
  function close() {
    if (!busy) {
      setModal("");
      setError("");
    }
  }
  function go(name: string) {
    setPage(name);
    setSearch("");
    setFilter("");
    setMenu(false);
  }
  async function run(type: string, p?: Project, args: Payload = {}) {
    if (locked.current && type === "list") return;
    if (locked.current && busy) return;
    locked.current = true;
    if (type !== "list") setBusy(type);
    if (type !== "list") setError("");
    const seq = ++sequence.current;
    try {
      const result = await api(type, {
        ...(p ? { Path: p.Path, Head: p.Head, Files: p.Files } : {}),
        ...args,
      });
      if (seq !== sequence.current) return;
      if (type === "browse") {
        if (result.Folder) setFolder(result.Folder);
        if (result.Error) setError(result.Error);
        return;
      }
      setData(result);
      if (result.Error) {
        setError(result.Error);
        return;
      }
      if (type === "list") return;
      if (type !== "star") setModal("");
      if (["add", "clone", "demo"].includes(type)) go("Mes projets");
      if (messages[type]) {
        setToast(messages[type]);
        clearTimeout(timer.current);
        timer.current = window.setTimeout(() => setToast(""), 3200);
      }
    } catch {
      setError(
        "Relais est inaccessible. Relance l’application pour reprendre.",
      );
    } finally {
      if (seq === sequence.current) {
        locked.current = false;
        setBusy("");
      }
    }
  }
  useEffect(() => {
    run("start");
    const ping = setInterval(() => api("ping").catch(() => {}), 30000);
    return () => clearInterval(ping);
  }, []);
  useEffect(() => {
    const refresh = () => {
      if (!modal && !document.hidden) run("list");
    };
    const t = setInterval(refresh, 30000);
    const shortcut = (e: KeyboardEvent) => {
      if (e.ctrlKey && e.key === "k" && !modal) {
        e.preventDefault();
        searchRef.current?.focus();
      }
    };
    window.addEventListener("focus", refresh);
    window.addEventListener("keydown", shortcut);
    return () => {
      clearInterval(t);
      window.removeEventListener("focus", refresh);
      window.removeEventListener("keydown", shortcut);
    };
  }, [modal]);
  useEffect(() => {
    const warn = (e: BeforeUnloadEvent) => {
      if (dirty || busy) {
        e.preventDefault();
        e.returnValue = true;
      }
    };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty, busy]);
  const alerts = error && (
    <div className="error">
      <TriangleAlert />
      <span>{error}</span>
      <button
        className="flat icon"
        aria-label="Fermer l’alerte"
        onClick={() => setError("")}
      >
        <X />
      </button>
    </div>
  );
  const waiting = busy && (
    <div className="waiting">
      <LoaderCircle className="spin" />
      {busy === "demo" ? "Création des dépôts locaux…" : "Opération en cours…"}
    </div>
  );
  const connectForm = (
    <>
      <label>
        Adresse HTTPS du dépôt GitHub
        <input
          type="url"
          value={url}
          onChange={(e) => setUrl(e.target.value.trim())}
          placeholder="https://github.com/compte/projet.git"
        />
      </label>
      <p>
        {clone
          ? "Utilise l’adresse du projet déjà envoyé depuis ton autre PC."
          : "Utilise un dépôt vide pour ton premier envoi."}{" "}
        <a href="https://github.com/new" target="_blank" rel="noreferrer">
          Créer un dépôt privé ↗
        </a>
      </p>
    </>
  );
  const checked = (
    <label className="check">
      <input
        type="checkbox"
        checked={consent}
        onChange={(e) => setConsent(e.target.checked)}
      />
      J’ai vérifié que le dépôt GitHub est privé.
    </label>
  );
  function rows(p: Project) {
    const last = p.Log?.[0],
      push = !!(p.Files?.length || p.Ahead);
    return (
      <article key={p.Path} className="project">
        <button
          className="projectName flat"
          title={p.Path}
          onClick={() => open("info", p)}
        >
          <Icon p={p} />
          <span className="lines">
            <strong>{p.Name}</strong>
            <small>
              <GitBranch />
              {p.Branch || "Indisponible"}
            </small>
          </span>
        </button>
        <div className="status">
          <Badge p={p} />
        </div>
        <button
          className="last flat"
          onClick={() => open("info", p)}
          title={last?.Title}
        >
          <span className="lines">
            <strong>{last?.Title || "Aucune version"}</strong>
            <small>{last ? ago(last.Date) : "En local"}</small>
          </span>
        </button>
        <div className="actions">
          {p.Remote ? (
            <>
              <button
                disabled={!!busy || !!p.Problem}
                className={p.Behind ? "tinted" : ""}
                onClick={() => open("pull", p)}
              >
                <ArrowDown />
                Pull
              </button>
              <button
                disabled={!!busy || !!p.Problem || !push}
                className={push ? "tinted" : ""}
                onClick={() => open("push", p)}
              >
                <ArrowUp />
                Push
              </button>
            </>
          ) : (
            <button
              disabled={!!busy || !!p.Problem}
              onClick={() => open("connect", p)}
            >
              <Cloud />
              Relier à GitHub
            </button>
          )}
          <button
            aria-label={"Détails de " + p.Name}
            className="flat icon more"
            onClick={() => open("info", p)}
          >
            <Ellipsis />
          </button>
        </div>
      </article>
    );
  }
  function timeline(ps: Project[]) {
    const logs = ps
      .flatMap((p) => (p.Log || []).map((v) => ({ p, v })))
      .sort((a, b) => Date.parse(b.v.Date) - Date.parse(a.v.Date));
    return logs.length ? (
      <div className="timeline">
        {logs.map(({ p, v }) => (
          <div className="entry" key={p.Path + v.ID}>
            <GitCommitHorizontal />
            <div className="lines">
              <strong>{v.Title}</strong>
              <small>
                {p.Name} · {v.Device} ·{" "}
                {new Date(v.Date).toLocaleString("fr-FR")} · {v.ID.slice(0, 7)}
              </small>
            </div>
            {v.ID === p.Head ? (
              <span className="current">Actuelle</span>
            ) : (
              <button onClick={() => open("restore", p, v)}>
                <RotateCcw />
                Restaurer
              </button>
            )}
          </div>
        ))}
      </div>
    ) : (
      <p>Aucune version pour le moment.</p>
    );
  }
  const files = selected?.Files;
  const changed = files?.length || 0;
  const showFiles = !!changed && (
    <div className="files">
      {files?.map((f) => (
        <div key={f.File}>
          <FileCode2 />
          {f.File}
          <small>
            {f.Kind === "??" || f.Kind === "A"
              ? "Ajout"
              : f.Kind === "D"
                ? "Suppression"
                : "Modification"}
          </small>
        </div>
      ))}
    </div>
  );
  return (
    <div className={"shell" + (menu ? " menu" : "")}>
      {menu && <div className="scrim" onClick={() => setMenu(false)} />}
      <aside>
        <div className="logo">
          <img src="logo.svg" alt="" />
          Relais
        </div>
        <div className="navLabel">Espace de travail</div>
        <nav>
          {["Mes projets", "Favoris", "Historique"].map((n, i) => {
            const Item = [FolderGit2, Star, History][i];
            return (
              <button
                key={n}
                className={page === n ? "active" : ""}
                onClick={() => go(n)}
              >
                <Item />
                {n}
                {i === 0 && <span className="count">{all.length}</span>}
              </button>
            );
          })}
        </nav>
        {all.some((p) => p.Star) && (
          <>
            <div className="navLabel quick">Accès rapide</div>
            <nav className="pinned">
              {all
                .filter((p) => p.Star)
                .slice(0, 6)
                .map((p) => (
                  <button key={p.Path} onClick={() => open("info", p)}>
                    <Icon p={p} />
                    <span>{p.Name}</span>
                  </button>
                ))}
            </nav>
          </>
        )}
        <nav className="bottom">
          <button onClick={() => open("guide")}>
            <CircleHelp />
            Aide
          </button>
          <button onClick={() => open("settings")}>
            <Settings />
            Paramètres
          </button>
        </nav>
        <button className="device flat" onClick={() => open("settings")}>
          <span>
            <Monitor />
          </span>
          <div className="lines">
            <strong>{data.Device || "Cet ordinateur"}</strong>
            <small>Ce PC</small>
          </div>
          <ChevronRight />
        </button>
      </aside>
      <main>
        <header className="heading">
          <button
            className="mobile icon"
            aria-label="Menu"
            onClick={() => setMenu(true)}
          >
            <PanelLeft />
          </button>
          <h1>{page}</h1>
          <button
            className="icon refresh"
            title="Actualiser les dépôts"
            aria-label="Actualiser"
            disabled={!!busy}
            onClick={() => run("refresh")}
          >
            <RefreshCw className={busy ? "spin" : ""} />
          </button>
          <button
            className="primary add"
            onClick={() => open("add")}
            disabled={!!busy}
          >
            <Plus />
            Ajouter un projet
          </button>
        </header>
        {!modal && alerts}
        {!data.Git && !busy && (
          <p>
            <a
              href="https://git-scm.com/downloads/win"
              target="_blank"
              rel="noreferrer"
            >
              Télécharger Git pour Windows ↗
            </a>
          </p>
        )}
        {!historyPage && (
          <div className="summary">
            <RelayArt />
            <div className="summaryBody">
              <div className="summaryTitle">
                <Cloud />
                Synchronisation
              </div>
              <div className="metrics">
                {statuses.slice(0, 3).map((name, i) => {
                  const Symbol = [CloudCheck, ArrowUp, ArrowDown][i];
                  return (
                    <button
                      key={name}
                      onClick={() => setFilter(filter === name ? "" : name)}
                      className={
                        "metric flat s" + i + (filter === name ? " chosen" : "")
                      }
                    >
                      <b>{projects.filter((p) => status(p) === name).length}</b>
                      <span>
                        <Symbol />
                        {name}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>
          </div>
        )}
        {all.length > 0 && (
          <div className="tools">
            <div className="search">
              <Search />
              <input
                ref={searchRef}
                placeholder="Rechercher un projet…"
                aria-label="Rechercher"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
              {search ? (
                <button
                  className="flat icon"
                  aria-label="Effacer"
                  onClick={() => setSearch("")}
                >
                  <X />
                </button>
              ) : (
                <kbd>Ctrl K</kbd>
              )}
            </div>
            <div className="select">
              <SlidersHorizontal />
              <select
                aria-label="Filtrer par état"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
              >
                <option value="">Tous les états</option>
                {statuses.map((s) => (
                  <option key={s}>{s}</option>
                ))}
              </select>
              <ChevronDown />
            </div>
            {!historyPage && (
              <div className="switch">
                {[false, true].map((g) => (
                  <button
                    key={String(g)}
                    aria-label={g ? "Grille" : "Liste"}
                    aria-pressed={g === grid}
                    className="icon flat"
                    onClick={() => {
                      setGrid(g);
                      localStorage.layout = g ? "grid" : "list";
                    }}
                  >
                    {g ? <LayoutGrid /> : <List />}
                  </button>
                ))}
              </div>
            )}
          </div>
        )}
        {all.some((p) => p.Example) && (
          <div className="demoNote">
            <Box />
            Exemples locaux actifs · Les projets de démonstration restent sur ce
            PC.
          </div>
        )}
        {!all.length ? (
          <div className="empty">
            <div className="emptyIcon">
              <FolderGit2 />
            </div>
            <h2>{busy ? "Ouverture de Relais…" : "Ton premier projet"}</h2>
            {!busy && (
              <>
                <p>
                  Choisis un dossier sur ce PC ou récupère un dépôt GitHub
                  privé.
                </p>
                <div className="group">
                  <button className="primary" onClick={() => open("add")}>
                    <FolderOpen />
                    Choisir un projet
                  </button>
                  <button onClick={() => open("demo")}>
                    Essayer les exemples
                    <ArrowUpRight />
                  </button>
                </div>
              </>
            )}
          </div>
        ) : !visible.length ? (
          <div className="empty">
            <h2>
              {page === "Favoris" && !projects.length
                ? "Aucun favori"
                : "Aucun projet trouvé"}
            </h2>
            <p>
              {page === "Favoris" && !projects.length
                ? "Clique sur l’étoile dans les détails d’un projet."
                : "Modifie ta recherche ou tes filtres."}
            </p>
            <button onClick={() => go("Mes projets")}>
              Voir tous les projets
            </button>
          </div>
        ) : historyPage ? (
          timeline(visible)
        ) : (
          <section className={grid ? "grid" : "table"}>
            {!grid && (
              <div className="labels">
                <span>Projet</span>
                <span>État</span>
                <span>Dernière version</span>
                <span>Actions</span>
              </div>
            )}
            {visible.map(rows)}
          </section>
        )}
        {!!all.length && (
          <footer>
            <span>
              {visible.length} projet{visible.length > 1 ? "s" : ""}
            </span>
            {busy ? (
              waiting
            ) : (
              <span>
                <Clock3 />{" "}
                {all.some((p) => p.Remote && !p.Checked)
                  ? "Vérification nécessaire"
                  : all.some((p) => p.Checked)
                    ? "Dernière vérification à " +
                      new Date(
                        Math.min(
                          ...all.filter((p) => p.Checked).map((p) => p.Checked),
                        ) * 1000,
                      ).toLocaleTimeString("fr-FR", {
                        hour: "2-digit",
                        minute: "2-digit",
                      })
                    : "Stockage local"}
              </span>
            )}
          </footer>
        )}
      </main>
      {toast && !modal && (
        <div className="toast" role="status">
          <Check />
          {toast}
        </div>
      )}
      {modal && (
        <Modal
          key={modal}
          title={modal === "info" && selected ? selected.Name : titles[modal]}
          close={close}
        >
          {alerts}
          {waiting}
          {modal === "guide" && (
            <>
              <h3>1. Sur le premier PC</h3>
              <p>
                Git est inclus dans la version autonome. Crée un dépôt GitHub
                privé vide, sans README. Ajoute ton dossier local de confiance
                et colle l’adresse HTTPS du dépôt. Si le projet figure déjà dans
                la liste, clique sur « Relier à GitHub ».
              </p>
              <h3>2. Avant de changer de PC</h3>
              <p>
                Clique sur Push, vérifie les fichiers, donne un nom à la version
                puis confirme. Connecte-toi avec GitHub si demandé. Attends la
                confirmation de l’envoi.
              </p>
              <h3>3. Sur le deuxième PC</h3>
              <p>
                Choisis « Ajouter un projet », puis « Depuis GitHub ». Pour les
                prochaines fois, utilise Pull avant de travailler. Si Relais est
                déjà dans la liste sur les deux PC, relie-le au même dépôt puis
                utilise Pull.
              </p>
              <h3>En cas d’erreur</h3>
              <p>
                Restaure une ancienne version depuis l’historique, puis
                envoie-la. Si les deux PC ont divergé, Relais s’arrête. Utilise
                Git ou VS Code pour fusionner les versions.
              </p>
              {!all.some((p) => p.Example) && (
                <button onClick={() => open("demo")}>
                  Essayer les exemples
                </button>
              )}
            </>
          )}
          {modal === "settings" && (
            <>
              <label>
                Nom de ce PC
                <input
                  maxLength={40}
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                />
              </label>
              <p>
                Ce nom sera visible dans les prochains commits comme nom
                d’auteur, avec l’adresse relais@localhost.
              </p>
              <p>Relais 0.2.0 · {data.Git || "Git introuvable"}</p>
              <button
                className="primary"
                disabled={!!busy || !value.trim()}
                onClick={() => run("settings", undefined, { Value: value })}
              >
                Enregistrer
              </button>
              <Rule />
            </>
          )}
          {modal === "demo" && (
            <>
              <p>
                Relais crée quatre petits projets Git avec des dépôts de test
                sur ce PC. Tu pourras tester Push, Pull et la restauration sans
                compte GitHub.
              </p>
              <p>
                Tu pourras les retirer de la liste sans effacer les fichiers.
              </p>
              <button
                className="primary"
                disabled={!!busy}
                onClick={() => run("demo")}
              >
                Créer les exemples
              </button>
            </>
          )}
          {modal === "add" && (
            <>
              <div className="switch tabs">
                <button aria-pressed={!clone} onClick={() => setClone(false)}>
                  <Folder />
                  Sur ce PC
                </button>
                <button aria-pressed={clone} onClick={() => setClone(true)}>
                  <Download />
                  Depuis GitHub
                </button>
              </div>
              {clone && connectForm}
              <label>
                {clone ? "Dossier de destination vide" : "Dossier du projet"}
                <div className="group browse">
                  <input
                    placeholder={"C:\\Projets\\mon-app"}
                    value={folder}
                    onChange={(e) => setFolder(e.target.value)}
                  />
                  <button aria-label="Parcourir" onClick={() => run("browse")}>
                    <FolderOpen />
                  </button>
                </div>
              </label>
              {!clone && (
                <>
                  <p>
                    Choisis un projet de confiance. Relais initialisera Git si
                    nécessaire. Aucun fichier ne sera envoyé en l’ajoutant.
                  </p>
                  <label>
                    Adresse GitHub HTTPS (facultatif)
                    <input
                      placeholder="https://github.com/compte/projet.git"
                      value={url}
                      onChange={(e) => setUrl(e.target.value.trim())}
                    />
                  </label>
                  <p>
                    Un dépôt existant garde son adresse.{" "}
                    <a
                      href="https://github.com/new"
                      target="_blank"
                      rel="noreferrer"
                    >
                      Créer un dépôt privé vide ↗
                    </a>
                  </p>
                </>
              )}
              {url && checked}
              <button
                className="primary full"
                disabled={
                  !!busy ||
                  !folder.trim() ||
                  (clone && !url) ||
                  (!!url && !consent)
                }
                onClick={() =>
                  run(clone ? "clone" : "add", undefined, {
                    Path: folder.trim(),
                    URL: url,
                  })
                }
              >
                {clone ? "Récupérer le projet" : "Ajouter le projet"}
              </button>
            </>
          )}
          {selected && (
            <>
              {modal === "info" ? (
                <>
                  <div className="group">
                    <Badge p={selected} />
                    <button
                      className={
                        "icon flat " + (selected.Star ? "favorite" : "")
                      }
                      aria-label="Favori"
                      aria-pressed={selected.Star}
                      onClick={() => run("star", selected)}
                    >
                      <Star />
                    </button>
                  </div>
                  <p>
                    {selected.Path}
                    <br />
                    {selected.Example
                      ? "Exemple local"
                      : selected.Remote || "Aucun dépôt GitHub relié"}{" "}
                    · {selected.Branch}
                  </p>
                  {selected.Problem && (
                    <div className="error">{selected.Problem}</div>
                  )}
                  <div className="group wrap">
                    <button onClick={() => run("open", selected)}>
                      <FolderOpen />
                      Dossier
                    </button>
                    <button onClick={() => run("code", selected)}>
                      <CodeXml />
                      VS Code
                    </button>
                    {!selected.Remote && (
                      <button onClick={() => open("connect", selected)}>
                        <Cloud />
                        Relier à GitHub
                      </button>
                    )}
                  </div>
                  <h3>Changements ({changed})</h3>
                  {showFiles}
                  <p>
                    À envoyer · {selected.Ahead}{" "}
                    {selected.Ahead === 1 ? "version" : "versions"} / À
                    récupérer · {selected.Behind}
                  </p>
                  <div className="group wrap">
                    {!!changed && (
                      <button onClick={() => open("commit", selected)}>
                        Enregistrer en local
                      </button>
                    )}
                    {selected.Remote && (
                      <>
                        <button onClick={() => open("pull", selected)}>
                          <ArrowDown />
                          Pull
                        </button>
                        <button
                          className="primary"
                          disabled={!changed && !selected.Ahead}
                          onClick={() => open("push", selected)}
                        >
                          <ArrowUp />
                          Push
                        </button>
                      </>
                    )}
                  </div>
                  <h3>Historique</h3>
                  {timeline([selected])}
                  <button
                    className="flat danger"
                    onClick={() => open("remove", selected)}
                  >
                    <Trash2 />
                    Retirer de la liste
                  </button>
                </>
              ) : (
                <p className="projectHint">
                  <Icon p={selected} />
                  {selected.Name} · {selected.Branch}
                </p>
              )}
              {modal === "connect" && (
                <>
                  {connectForm}
                  {checked}
                  <button
                    className="primary"
                    disabled={!!busy || !url || !consent}
                    onClick={() => run("connect", selected, { URL: url })}
                  >
                    Relier le dépôt
                  </button>
                </>
              )}
              {modal === "remove" && (
                <>
                  <p>
                    Le dossier et les versions Git resteront sur le disque.
                    {changed || selected.Ahead
                      ? " Attention, ce PC contient des changements non envoyés."
                      : ""}
                  </p>
                  <button
                    disabled={!!busy}
                    onClick={() => run("remove", selected)}
                  >
                    Retirer de la liste
                  </button>
                </>
              )}
              {modal === "restore" && version && (
                <>
                  <p>
                    Créer une nouvelle version avec tout le contenu de «{" "}
                    {version.Title} » ({version.ID.slice(0, 7)}) ? Les versions
                    suivantes resteront dans l’historique.
                  </p>
                  {!!changed && (
                    <p>Enregistre d’abord les modifications locales.</p>
                  )}
                  <button
                    className="primary"
                    disabled={!!busy || !!changed}
                    onClick={() =>
                      run("restore", selected, { Value: version.ID })
                    }
                  >
                    Restaurer sur ce PC
                  </button>
                </>
              )}
              {modal === "pull" && (
                <>
                  <p>
                    Relais va vérifier le dépôt et récupérer les versions
                    disponibles. Les historiques divergents bloquent la mise à
                    jour.
                  </p>
                  {!!changed && (
                    <p>Enregistre d’abord les modifications locales.</p>
                  )}
                  <button
                    className="primary"
                    disabled={!!busy || !!changed}
                    onClick={() => run("pull", selected)}
                  >
                    Récupérer maintenant
                  </button>
                </>
              )}
              {["push", "commit"].includes(modal) && (
                <>
                  {modal === "push" && (
                    <p>
                      {selected.Example
                        ? "Destination de test sur ce PC"
                        : selected.Remote}
                      <br />
                      {selected.Ahead > 0 && (
                        <>Versions locales à envoyer · {selected.Ahead}</>
                      )}
                    </p>
                  )}
                  {!!changed && (
                    <>
                      <label>
                        Nom de la version
                        <input
                          placeholder="Ex. Correction du menu"
                          value={value}
                          onChange={(e) => setValue(e.target.value)}
                          maxLength={160}
                        />
                      </label>
                      <p>
                        Tous les changements ci-dessous seront inclus. Vérifie
                        qu’ils ne contiennent aucun secret.
                      </p>
                      {showFiles}
                    </>
                  )}
                  {modal === "push" && !selected.Example && checked}
                  <button
                    className="primary full"
                    disabled={
                      !!busy ||
                      (!!changed && !value.trim()) ||
                      (modal === "push" && !selected.Example && !consent)
                    }
                    onClick={() =>
                      run(modal, selected, { Value: value.trim() })
                    }
                  >
                    {modal === "commit"
                      ? "Enregistrer sur ce PC"
                      : changed
                        ? "Enregistrer et envoyer"
                        : "Envoyer les versions"}
                  </button>
                </>
              )}
            </>
          )}
        </Modal>
      )}
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
