// Run from the main branch of a clean checkout after npm ci.
import { execFileSync } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { createHash } from "node:crypto";

function exec(cmd, args, env = {}) {
  execFileSync(cmd, args, {
    stdio: "inherit",
    env: { ...process.env, ...env },
  });
}
const git = (...args) => exec("git", args);
const owner = process.env.RELAIS_OWNER;
if (owner && !/^[a-zA-Z0-9-]+$/.test(owner))
  throw Error("Compte GitHub invalide");
const hint = owner
  ? " -X main.suggestedRemote=https://github.com/" + owner + "/Relais.git"
  : "";
const version = "2.56.1.2";
const asset = "package/MinGit.zip";
const checksum =
  "e9a9cad9be796c049d2bf709aadb728d85615011675b8e0c67548bda66f30d28";
const url =
  "https://github.com/git-for-windows/git/releases/download/v2.56.1.windows.2/MinGit-" +
  version +
  "-64-bit.zip";
if (
  execFileSync("git", ["status", "--porcelain"]).length ||
  execFileSync("git", ["branch", "--show-current"]).toString().trim() !== "main"
) {
  throw Error("Préparer une version validée sur main avant la compilation.");
}
await mkdir("package", { recursive: true });
let b;
try {
  b = await readFile(asset);
} catch (e) {
  if (e.code !== "ENOENT") throw e;
  const response = await fetch(url);
  if (!response.ok) throw Error("Échec du téléchargement de MinGit.");
  b = Buffer.from(await response.arrayBuffer());
}
if (createHash("sha256").update(b).digest("hex") !== checksum)
  throw Error("Empreinte MinGit incorrecte.");
await writeFile(asset, b);
git(
  "bundle",
  "create",
  "package/Relais.bundle",
  "refs/heads/main",
  "--tags",
  "HEAD",
);
git("bundle", "verify", "package/Relais.bundle");
exec(process.execPath, ["node_modules/typescript/bin/tsc"]);
await import("./build.mjs");
exec("go", ["test", "-count=1", "./..."]);
exec(
  "go",
  [
    "build",
    "-tags",
    "portable",
    "-trimpath",
    "-buildvcs=false",
    "-ldflags=-s -w -H=windowsgui" + hint,
    "-o",
    "package/Relais.exe",
    ".",
  ],
  { GOOS: "windows", GOARCH: "amd64", CGO_ENABLED: "0" },
);
