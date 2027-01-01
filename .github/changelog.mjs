import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

function entries(markdown, pendingOnly) {
  const lines = [];
  let pending = false;
  for (const line of markdown.split(/\r?\n/)) {
    if (/^#{1,2}\s/.test(line)) pending = line.trim() === "## Sin publicar";
    if (pendingOnly && !pending) continue;
    if (!line.startsWith("- ")) continue;
    const text = line.slice(2).toLowerCase().replace(/[^\p{L}\p{N}]+/gu, " ").trim();
    if (text.split(" ").length >= 3) lines.push(text);
  }
  return lines;
}

export function documented(before, after) {
  const existing = new Set(entries(before, false));
  return entries(after, true).some(line => !existing.has(line));
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const base = process.argv[2];
  if (!/^[0-9a-f]{40}$/.test(base)) throw Error("Falta una base de comparación válida");
  const git = (...args) => execFileSync("git", args, { encoding: "utf8" });
  const file = "CHANGELOG.md";
  const old = git("ls-tree", base, "--", file) ? git("show", base + ":" + file) : "";
  if (!documented(old, readFileSync(file, "utf8"))) {
    console.error("::error file=CHANGELOG.md::Añade una viñeta nueva de al menos tres palabras bajo «## Sin publicar».");
    process.exitCode = 1;
  }
}
