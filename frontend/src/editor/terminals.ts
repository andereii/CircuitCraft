import { item } from "./model";

/** Circuit units. Parts snap to half of PITCH, so every terminal stays on the grid. */
export const PITCH = 24;
export const TERMINAL_Y = 40;
export type Point = { x: number; y: number };
type Layout = { top: number[]; bottom: number[]; pitch?: number };

const GAP = -1;
const range = (from: number, to: number) =>
  Array.from({ length: to - from }, (_, i) => from + i);

/**
 * Terminal indices by side, left to right. The engine addresses terminals by
 * index, so only their position may change here. Each pole or coil keeps its
 * two ends on the same vertical line.
 */
const relay = { top: [0, GAP, 2], bottom: [1, GAP, 3] };
const socketRelay = { top: [0, GAP, 2], bottom: [1, 3, 4] };
const starDelta = { top: [0, 1, 2, 3], bottom: [4, 5, 6, GAP] };
const stepDrive = { top: [0, 1, 2, 7], bottom: [3, 4, 5, 6] };
const threePolesAndAuxiliaries = {
  top: [0, 1, 2, 6, 8],
  bottom: [3, 4, 5, 7, 9],
};
const layouts: Record<number, Layout> = {
  118: { top: [0, 1, 4], bottom: [2, 3] },
  119: { top: [0, 1, 2, 5], bottom: [3, 4] },
  315: { top: [0, 1, 2, 3], bottom: [4] },
  502: starDelta,
  504: { top: [0, 1, 2], bottom: [3, 4, GAP] },
  506: starDelta,
  507: starDelta,
  508: starDelta,
  510: { top: [0, 1, 2], bottom: [3, 4, GAP] },
  511: { top: [0, 1, 2, 3], bottom: [4, 5] },
  603: { top: [0, GAP, 1, GAP, 2, GAP], bottom: [6, 3, 7, 4, 8, 5] },
  604: { top: [0, 1, 2, 6], bottom: [3, 4, 5, GAP] },
  605: { top: [0, 1], bottom: [GAP, 2] },
  606: { top: [0, 1, 2], bottom: [GAP, GAP, 3] },
  607: { top: [0, 1, GAP, 2], bottom: [3, 4, 5, 6] },
  609: { top: [2, 3, 4, 5, 6, 7], bottom: [0, 1] },
  610: { top: [0, 1, 2], bottom: [3, 4, GAP] },
  611: { top: [0, 1, GAP, 2], bottom: [3, 4, 5, 6] },
  612: { top: [0, 1, 2, 3], bottom: [4, 5] },
  614: { top: [2, 3, 4, 5, 6], bottom: [0, 1] },
  615: { top: [0, 1, 2, 3, 8], bottom: [4, 5, 6, 7, GAP] },
  616: stepDrive,
  617: stepDrive,
  907: {
    top: [0, GAP, GAP, 2, GAP],
    bottom: [1, GAP, 3, GAP, 4],
    pitch: PITCH / 2,
  },
  1011: { top: [0, 1, 2, 3], bottom: [4, GAP, GAP, GAP] },
  1101: relay,
  1102: relay,
  1103: { top: [6, 0, 1, 2], bottom: [7, 3, 4, 5] },
  1104: { top: [6, 8, 0, 1, 2], bottom: [7, GAP, 3, 4, 5] },
  1109: { top: [0, 1, 4], bottom: [2, 3, 5] },
  1111: relay,
  1112: {
    top: [0, GAP, GAP, 3, GAP],
    bottom: [1, GAP, 2, GAP, 4],
    pitch: PITCH / 2,
  },
  1403: { top: [GAP, 0, 1], bottom: [2] },
  1702: starDelta,
  1705: threePolesAndAuxiliaries,
  1706: threePolesAndAuxiliaries,
  1709: { top: [0, 2, 4, 6, 8, 10], bottom: [1, 3, 5, 7, 9, 11] },
  1710: { top: [0, 2], bottom: [1, 3] },
  1713: socketRelay,
  1714: socketRelay,
  1715: socketRelay,
  1719: { top: [0, 2, 4, 6], bottom: [1, 3, 5, 7] },
};
const topOnly = [
  102, 103, 113, 121, 1105, 1106, 1107, 1108, 1221, 1223, 1224, 1413, 1502,
  1510, 1512, 1701, 1924,
];
const bottomOnly = [
  1220, 1225, 1318, 1319, 1412, 1501, 1511, 1513, 1515, 1516, 1925,
];

/** 3D panel parts share the terminals of their 2D counterparts. */
const flat = (code: number) => (code > 1800 && code < 1900 ? code - 100 : code);
export const isJunction = (code: number) => code === 1227 || code === 1911;
export const isSupply = (code: number) =>
  code >= 101 && code <= 112 && code !== 103;

/** Terminals drawn on the top side when the code has no explicit layout. */
function topCount(code: number, n: number) {
  const { group } = item(code);
  if (topOnly.includes(code)) return n;
  if (bottomOnly.includes(code) || code <= 112) return 0;
  if (group === 5 && code !== 514) return n;
  if ([1216, 1217, 1219].includes(code)) return 2;
  if (code === 1218) return 3;
  if (code === 1222) return 4;
  if ([814, 815, 1406, 1409].includes(code)) return 1;
  if (group >= 12 && group <= 14) return n - 1;
  if (group >= 7 && group <= 9 && n === 3) return 1;
  return Math.ceil(n / 2);
}
function layout(code: number, n: number): Layout {
  const c = flat(code);
  const fixed = layouts[c];
  if (fixed && n === item(c).pins.length) return fixed;
  const a = topCount(c, n);
  return { top: range(0, a), bottom: range(a, n) };
}
export function terminal(code: number, n: number, i: number): Point {
  if (isJunction(code)) return { x: 0, y: 0 };
  const { top, bottom, pitch = PITCH } = layout(code, n);
  const above = top.includes(i);
  const row = above ? top : bottom;
  return {
    x: (row.indexOf(i) - (row.length - 1) / 2) * pitch,
    y: above ? -TERMINAL_Y : TERMINAL_Y,
  };
}
export function span(code: number, n: number) {
  if (isJunction(code)) return 24;
  const { group, index } = item(code);
  if ((group === 17 || group === 18) && index >= 21)
    return 66 + (index - 21) * 30;
  const { top, bottom, pitch = PITCH } = layout(code, n);
  const contacts = (group === 7 || group === 8) && n > 2;
  return Math.max(
    contacts ? 72 : 66,
    (Math.max(top.length, bottom.length) - 1) * pitch + PITCH,
  );
}

/** Symbols without a filled body, whose leads must stop at the drawn contact. */
function isOpen(code: number, n: number) {
  const { group } = item(code);
  if (group === 9) return code !== 908 && !(n === 3 && code !== 907);
  return (
    [2, 3, 4, 7].includes(group) ||
    (group === 8 && code !== 801) ||
    (code >= 1301 && code <= 1305) ||
    (code >= 1917 && code <= 1923) ||
    [
      114, 116, 601, 602, 603, 1101, 1102, 1103, 1104, 1111, 1112, 1403, 1406,
      1407, 1409, 1410, 1411,
    ].includes(code)
  );
}
/** Lead from a terminal to its symbol. Filled bodies hide the inner end. */
export function lead(code: number, n: number, { x, y }: Point, reach: number) {
  const side = Math.sign(y);
  if (!side) return "";
  const start = `M${x} ${side * reach}`;
  if ((item(code).group === 5 && code !== 514) || code === 121)
    return `${start}V${side * 26}L${x * 0.35} ${side * 8}`;
  const end = isSupply(code)
    ? 0
    : code === 103 || code === 113
      ? -2
      : code === 120
        ? 4
        : [1014, 1015].includes(code)
          ? 0
          : isOpen(code, n)
            ? 17
            : 10;
  return `${start}V${side * end}`;
}
