import { build } from "esbuild";
import { copyFile, mkdir } from "node:fs/promises";
await mkdir("dist", { recursive: true });
await build({
  entryPoints: ["ui/app.tsx"],
  bundle: true,
  minify: true,
  outdir: "dist",
  jsx: "automatic",
  legalComments: "eof",
  loader: { ".woff2": "file" },
});
for (const f of ["index.html", "logo.svg"])
  await copyFile("ui/" + f, "dist/" + f);
