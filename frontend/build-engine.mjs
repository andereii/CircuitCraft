import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";
const root = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim();
mkdirSync("public/engine", { recursive: true });
copyFileSync(
  join(root, "lib", "wasm", "wasm_exec.js"),
  "public/engine/wasm_exec.js",
);
execFileSync(
  "go",
  [
    "build",
    "-trimpath",
    "-ldflags=-s -w",
    "-o",
    "public/engine/sim.wasm",
    "../cmd/wasm",
  ],
  {
    stdio: "inherit",
    env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" },
  },
);
