import test from "node:test";
import assert from "node:assert/strict";
import { documented } from "./changelog.mjs";

const header = "## Sin publicar\n";
const old = header + "- Se añade zoom.\n";
for (const [name, next, expected] of [
  ["entrada nueva", old + "- Ajusta la rejilla al mover.", true],
  ["sin edición", old, false],
  ["solo formato", header + "- SE  AÑADE zoom!", false],
  ["eliminación", header, false],
  ["duplicado", old + "- Se añade zoom.", false],
  ["viñeta vacía", old + "-   ", false],
  ["otra sección", old + "## Anterior\n- Se incorpora un atajo.", false],
  ["finales de Windows", header.replace("\n", "\r\n") + "- Se corrige el contraste.", true],
]) {
  test(name, () => assert.equal(documented(old, next), expected));
}
