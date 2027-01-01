import data from "./catalog.json";
import { span, terminal } from "./terminals";
export const groups = [
  ["Alimentación", "Power supply"],
  ["Fusibles y seccionadores", "Fuses & disconnects"],
  ["Protecciones", "Protection"],
  ["Contactores e interruptores", "Contactors & switches"],
  ["Motores", "Motors"],
  ["Potencia", "Power electronics"],
  ["Contactos auxiliares", "Auxiliary contacts"],
  ["Maniobra", "Controls"],
  ["Detectores", "Sensors"],
  ["Bobinas y señalización", "Coils & indicators"],
  ["Relés electrónicos", "Electronic relays"],
  ["Lógica", "Logic"],
  ["Ladder", "Ladder"],
  ["GRAFCET", "GRAFCET"],
  ["Entradas y salidas", "Inputs & outputs"],
  ["Neumática", "Pneumatics"],
  ["Panel 2D", "2D panel"],
  ["Panel 3D", "3D panel"],
  ["Cables y conexiones", "Wiring & terminals"],
];
export const catalog = data.map(([id, es, en, pins]) => ({
  code: Number(id),
  es: String(es),
  en: String(en),
  pins: String(pins).split(" ").filter(Boolean),
  group: Math.floor(Number(id) / 100),
  index: Number(id) % 100,
}));
export type Item = (typeof catalog)[number];
export const byCode = new Map(catalog.map((row) => [row.code, row]));
export const item = (code: number) => byCode.get(code)!;
export const toolCode = (c: number) =>
  [
    1226, 1320, 1321, 1905, 1906, 1907, 1908, 1909, 1910, 1912, 1913, 1914,
    1915, 1916,
  ].includes(c);
/** Contacts that spring back when released. */
export const isMomentary = (c: number) =>
  [801, 802, 803, 804, 805, 1716, 1816].includes(c);
/** Inputs that belong to a run: injected faults, surges and held buttons. */
export const isTransient = (c: number) =>
  isMomentary(c) || isProtection(c) || c === 314 || c === 315;
/** Devices that open on a fault and need rearming after a short circuit. */
export const isProtection = (c: number) =>
  (c > 200 && c < 314) ||
  ([17, 18].includes(Math.floor(c / 100)) && c % 100 >= 3 && c % 100 <= 6);
/** Whether voltage reaches a power pole. Auxiliary contacts do not count. */
export const isLive = (p: Part, signals: number[] = []) =>
  signals
    .slice(0, p.labels.length === 10 ? 6 : undefined)
    .some((value) => value > 0);
export const cableColors: Record<number, string> = {
  1226: "#de5050",
  1320: "#de5050",
  1321: "#6574b8",
  1906: "#3a87eb",
  1907: "#8aab2b",
  1908: "#de5050",
  1909: "#6574b8",
};
export type Pin = [number, number];
export type Wire = {
  A: Pin;
  B: Pin;
  width: number;
  color: string;
  horizontal: boolean;
  bundle: number;
};
export function device(
  ID: number,
  Code: number,
  Ref: string,
  x: number,
  y: number,
) {
  const def = item(Code);
  const Mode =
    Code >= 1601 && Code <= 1610
      ? [1601, 1606, 1608].includes(Code)
        ? "spring"
        : "hold"
      : "";
  return {
    ID,
    Code,
    Ref,
    x,
    y,
    Mode,
    Link: "",
    On: false,
    Off: [1007, 1009, 1213, 1315].includes(Code) ? 1000 : 0,
    Delay: Code === 1010 ? 0 : 1000,
    Limit: Code === 1010 ? 1440 : def.group === 16 || Code === 514 ? 50 : 1,
    Value:
      def.group === 16 || Code === 514 || (Code >= 607 && Code <= 614) ? 50 : 0,
    Bank: 0,
    Mask: 0x3f00,
    Days: 127,
    labels: [...def.pins],
    Channels: Array<string>(def.pins.length).fill(""),
    caption: "",
    show: true,
    angle: 0,
    color: "#23b675",
    scale: 1,
  };
}
export type Part = ReturnType<typeof device>;
export type Sheet = { title: string; parts: Part[]; wires: Wire[] };
export function reference(c: number, parts: Part[]) {
  const prefix =
    (
      {
        1001: "KM",
        1004: "Y",
        1512: "I0.",
        1513: "Q0.",
        1924: "X",
        1925: "X",
      } as Record<number, string>
    )[c] ||
    [
      "",
      "X",
      "F",
      "Q",
      "KM",
      "M",
      "G",
      "K",
      "S",
      "B",
      "H",
      "K",
      "U",
      "M",
      "E",
      "PLC",
      "A",
      "P",
      "P",
      "X",
    ][item(c).group];
  let n = prefix.endsWith(".") ? 0 : 1;
  while (parts.some((p) => p.Ref === prefix + n)) n++;
  return prefix + n;
}
export function example(): Sheet {
  const parts = [
    device(1, 106, "X1", 156, 94),
    device(2, 304, "QF1", 156, 220),
    device(3, 403, "KM1", 156, 338),
    device(4, 308, "F1", 156, 458),
    device(5, 501, "M1", 168, 590),
    device(6, 101, "L", 498, 94),
    device(7, 803, "S0", 498, 214),
    device(8, 802, "S1", 408, 350),
    device(9, 701, "KM1", 588, 350),
    device(10, 1001, "KM1", 498, 498),
    device(11, 102, "N", 498, 616),
  ];
  const wires: Wire[] = [];
  function add(a: number, i: number, b: number, j: number) {
    wires.push({
      A: [a, i],
      B: [b, j],
      color: "",
      width: 2,
      horizontal: false,
      bundle: 0,
    });
  }
  for (let k = 0; k < 3; k++) {
    add(1, k, 2, k);
    add(2, k + 3, 3, k);
    add(3, k + 3, 4, k);
    add(4, k + 3, 5, k);
  }
  add(6, 0, 7, 0);
  add(7, 1, 8, 0);
  add(7, 1, 9, 0);
  add(8, 1, 10, 0);
  add(9, 1, 10, 0);
  add(10, 1, 11, 0);
  return { title: "Marcha-paro.cc", parts, wires };
}
export const width = (p: Part) => span(p.Code, p.labels.length);
export const pinXY = (p: Part, i: number) =>
  terminal(p.Code, p.labels.length, i);
export function offset(p: Part, i: number) {
  const { x, y } = pinXY(p, i);
  const r = (p.angle * Math.PI) / 180;
  return {
    x: p.x + p.scale * (x * Math.cos(r) - y * Math.sin(r)),
    y: p.y + p.scale * (x * Math.sin(r) + y * Math.cos(r)),
  };
}
