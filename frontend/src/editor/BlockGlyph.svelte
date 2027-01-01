<script lang="ts">
  import { cableColors, item } from "./model";
  import type { Memory } from "./bridge";
  import type { Point } from "./terminals";
  import Contact from "./Contact.svelte";
  let {
    code,
    state,
    value = 0,
    w,
    top,
    bottom,
    pins,
    color,
    mark,
  }: {
    code: number;
    state?: Memory;
    value?: number;
    w: number;
    top: number[];
    bottom: number[];
    pins: Point[];
    color: string;
    mark: string;
  } = $props();
  const group = $derived(item(code).group);
  const i = $derived(code % 100);
  const active = $derived(state?.Active ?? false);
  const edge = $derived(w / 2 - 6);
  // Opaque, so that an energized body still hides the inner end of its leads.
  const body = $derived(
    active
      ? "color-mix(in srgb, var(--accent) 15%, var(--paper))"
      : "var(--paper)",
  );
  // Ladder function blocks 9–17 repeat logic blocks 7–15.
  const logic = $derived(
    group === 12 ? i : group === 13 && i >= 9 && i <= 17 ? i - 2 : 0,
  );
  const blocks: Record<number, string> = {
    1: "&",
    2: "≥1",
    3: "1",
    4: "=1",
    5: "&",
    6: "≥1",
    7: "RS",
    8: "÷2",
    9: "TON",
    10: "TP",
    11: "TOF",
    12: "BLK",
    13: "CLK",
    14: "CTU",
    15: "CTUD",
    16: "4b",
    17: "4b ×2",
    18: "±4b",
    19: "CTR10",
    20: "0/1",
    22: "BCD/7SEG",
    25: "SET",
  };
  const relays: Record<number, string> = {
    1105: "m<3 N",
    1106: "m<3",
    1107: "↻ 3∿N",
    1108: "↻ 3∿",
    1109: "U>",
    1110: "3U>",
  };
  const modules: Record<number, string> = {
    1501: "PC I",
    1502: "PC Q",
    1503: "PLC",
    1504: "LOGO 4DI/4DO",
    1505: "S7-1200",
    1506: "S7-1200 8DI/8DO",
    1507: "S7-1500",
    1508: "S7-1500 DI/DO",
    1509: "ET-200",
    1510: "ET-200 8DI",
    1511: "ET-200 8DO",
    1512: "DI",
    1513: "DO",
    1514: "CPU",
    1515: "1M",
    1516: "1L",
    1517: "UNO",
  };
  const panel: Record<number, string> = {
    1: "M 3∿",
    2: "M YΔ",
    3: "Q",
    4: "IΔn",
    5: "QF",
    6: "FR",
    7: "S",
    8: "QS",
    9: "KM",
    10: "K",
    11: "t+",
    12: "t−",
    13: "K",
    14: "KT",
    15: "K1",
    21: "S",
    22: "M",
    23: "L",
  };
  const segments = [
    "M-7 -16H7",
    "M10 -13V-3",
    "M10 3V13",
    "M-7 16H7",
    "M-10 3V13",
    "M-10 -13V-3",
    "M-7 0H7",
    "M16 16h.1",
  ];
  const travel = $derived((state?.Position ?? 300) / 1000);
</script>

{#snippet coil(x: number)}
  <rect x={x - 10} y="-9" width="20" height="18" fill={body} />
  <path d="M{x} -17V-9M{x} 9V17" />
{/snippet}
{#snippet emitter(x: number)}
  <path d="M{x} -17V17M{x - 6} -5H{x + 6}L{x} 5ZM{x - 6} 5H{x + 6}" />
{/snippet}
{#snippet spring(from: number, to: number)}
  {const step = $derived((to - from) / 6)}
  <path
    fill="none"
    stroke-width="1.3"
    d={"M" +
      from +
      " 0" +
      [1, 2, 3, 4, 5]
        .map((k) => `L${from + k * step} ${k % 2 ? -7 : 7}`)
        .join("") +
      `L${to} 0`}
  />
{/snippet}

{#if group === 10}
  {#if code === 1012 || code === 1013}
    <circle r="17" fill={active ? color : "var(--paper)"} />
    <path d="M-12 -12L12 12M12 -12L-12 12" />
    {#if code === 1013}<path
        fill="none"
        stroke-width="1.5"
        d="M20 -10H23V-16H27V-10H30"
      />{/if}
  {:else if code === 1014}
    <path d="M-15 7A15 15 0 0 1 15 7Z" />
  {:else if code === 1015}
    <path d="M-15 -7A15 15 0 0 0 15 -7Z" />
  {:else if code === 1016}
    <path d="M-8 -12H8L15 12H-15Z" />
    <path fill="none" d="M15 -9Q20 -4 19 3M21 -13Q28 -5 26 6" />
  {:else if code === 1017}
    <path d="M-17 -6H-6L12 -15V15L-6 6H-17Z" />
    <path fill="none" d="M17 -8Q23 0 17 8M22 -13Q32 0 22 13" />
  {:else if code === 1004}
    <rect x="-27" y="-14" width="36" height="28" fill={body} />
    <path d="M9 0H13M13 -8L29 8V-8L13 8Z" />
  {:else}
    <rect x={-edge} y="-15" width={edge * 2} height="30" fill={body} />
    {#if i >= 5 && i <= 7}
      <!-- Crossed cell: slow to operate. Solid cell: slow to release. -->
      {#if i !== 6}<path d="M-16 -15V15M-27 -15L-16 15M-16 -15L-27 15" />{/if}
      {#if i !== 5}
        {const x = $derived(i === 7 ? 16 : -27)}
        <rect {x} y="-15" width="11" height="30" fill="currentColor" />
      {/if}
      <text x={i === 7 ? 0 : 5} y="5">{["TON", "TOF", "T"][i - 5]}</text>
    {:else if code === 1003}
      <path fill="none" d="M-12 6H-5V-6H5V6H12" />
    {:else if code === 1008}
      <path fill="none" d="M-16 6H-10V-6H-3V6H3V-6H10V6H16" />
    {:else if code === 1009}
      <text x="-15" y="5">G</text>
      <path fill="none" d="M-5 6H-1V-6H2V6H8V-6H11V6H17" />
    {:else if code === 1010}
      <circle r="10" /><path d="M0 -6V0H5" />
    {:else if code !== 1001}
      <text y="5">{code === 1002 ? "RS" : "CTU"}</text>
    {/if}
  {/if}
{:else if [1101, 1102, 1103, 1104].includes(code)}
  <rect x={-w / 2 + 1} y="-17" width={w - 2} height="34" rx="2" />
  {const poles = $derived(code >= 1103 ? bottom.slice(-3) : bottom.slice(1))}
  {const mid = $derived(active ? 0 : -4.7)}
  <path
    stroke-dasharray="3 3"
    d="M{top[0] + 8} 2H{poles[poles.length - 1] + mid}"
  />
  {@render emitter(top[0])}
  {#if code === 1104}
    <path
      d="M{top[1]} -17V13H{top[0]}M{top[1] - 6} -5H{top[1] +
        6}L{top[1]} 5ZM{top[1] - 6} 5H{top[1] + 6}"
    />
  {/if}
  {#each poles as x}<Contact kind="no" {active} {x} />{/each}
  {#if code <= 1102}<text y="-4">{code === 1101 ? "=" : "∿"}</text>{/if}
{:else if code === 1111}
  <path stroke-dasharray="3 3" d="M-14 2H{24 - (active ? 0 : 4.7)}" />
  {@render coil(-24)}<Contact kind="no" {active} x={24} />
{:else if code === 1112}
  <path stroke-dasharray="3 3" d="M-14 2H{12 + (active ? 6.7 : -6.7)}" />
  {@render coil(-24)}<Contact kind="change" {active} x={12} />
{:else if code === 1221}
  <circle r="17" fill={active ? color : "var(--paper)"} />
  <path d="M-12 -12L12 12M12 -12L-12 12" />
{:else if code === 1223 || code === 1224}
  <rect x={-edge} y="-20" width={edge * 2} height="40" rx="3" />
  <g transform="scale(.85)">
    {#each segments as path, k}
      <path
        d={path}
        stroke-width="3.5"
        stroke={(state?.Bits ?? 127) & (1 << k) ? color : "var(--dots)"}
      />
    {/each}
  </g>
{:else if code === 1227 || code === 1911}
  <circle r="5" fill="currentColor" />
{:else if code === 1226 || code === 1320 || code === 1321 || (group === 19 && i <= 16)}
  <g fill="none" stroke={cableColors[code] ?? "currentColor"}>
    {#if i >= 12 && i <= 15 && group === 19}
      {const crossed = $derived(i === 13 || i === 15)}
      <g transform={i >= 14 ? "rotate(-90)" : undefined}>
        {#each [-12, 0, 12] as x}
          <path d="M{x} -20V-8L{crossed ? -x : x} 8V20" />
        {/each}
      </g>
    {:else if code === 1916}
      <path d="M-28 -6H-15M-28 0H-15M-28 6H-15M15 -6H28M15 0H28M15 6H28" />
      <rect x="-15" y="-11" width="30" height="22" rx="5" />
    {:else}
      <path
        stroke={code === 1910 ? "#3270ce" : undefined}
        d="M-24 12H0V-12H24"
        stroke-width={group === 19 && i < 5 ? i : 2.5}
      />
    {/if}
  </g>
{:else if code === 1318 || code === 1319}
  <circle r="17" /><text y="5">{code === 1318 ? "+" : "−"}</text>
{:else if group === 13 && i <= 5}
  <path d="M0 -17V-8M0 8V17M-14 -8H14M-14 8H14" />
  {#if code === 1302}<path d="M-11 11L11 -11" />
  {:else if i > 2}<text y="4" style="font-size:11px">
      {["P", "N", "1"][i - 3]}
    </text>{/if}
{:else if group === 13 && i <= 8}
  <circle r="15" fill={body} />
  <text y="5">{["", "S", "R"][i - 6]}</text>
{:else if code === 1401 || code === 1402 || code === 1414}
  <rect x="-17" y="-17" width="34" height="34" fill={body} />
  {#if code === 1401}<rect x="-13" y="-13" width="26" height="26" fill="none" />
  {:else if code === 1414}<path d="M-17 -12H17M-17 12H17" />{/if}
  <text y="5">{mark || (code === 1414 ? "M" : i - 1)}</text>
{:else if code === 1403}
  <path d="M0 -17V17" /><path d="M-15 0H15" stroke-width="3.5" />
  <path fill="none" d="M{24} -17V0H15" stroke-dasharray="3 3" />
{:else if code === 1404}
  <rect x={-edge} y="-14" width={edge * 2} height="28" />
  <text y="5">ACT</text>
{:else if code === 1405 || code === 1408}
  <rect x={-edge} y="-17" width={edge * 2} height="34" rx="2" />
  <text y="5">{code === 1405 ? "≥1" : "&"}</text>
{:else if [1406, 1407, 1409, 1410].includes(code)}
  {const double = $derived(code >= 1409)}
  {const gap = $derived(double ? 3 : 0)}
  {#each top as x}<path d="M{x} -17V{-gap}" />{/each}
  {#each bottom as x}<path d="M{x} {gap}V17" />{/each}
  <path d={double ? "M-24 -3H24M-24 3H24" : "M-24 0H24"} />
{:else if code === 1411}
  <path d="M0 -17V17" /><path d="M-6 -4H6L0 6Z" fill="currentColor" />
{:else if code === 1413 || code === 1924}
  <path d="M-16 -14H16V4L0 16L-16 4Z" />
{:else if code === 1412 || code === 1925}
  <path d="M-16 -16L0 -4L16 -16V13H-16Z" />
{:else if group === 15}
  <rect x={-w / 2 + 4} y="-20" width={w - 8} height="40" rx="3" />
  <text y="4" style={modules[code].length > 9 ? "font-size:11px" : undefined}>
    {modules[code]}
  </text>
  {#if code < 1515 || code > 1516}
    {#each pins as { x, y }, k}
      <circle
        cx={x}
        cy={Math.sign(y) * 13}
        r="1.9"
        stroke="none"
        fill={(state?.Bits ?? 0) & (1 << k) ? color : "var(--dots)"}
      />
    {/each}
  {/if}
{:else if group === 16 || code === 514}
  {#if code === 1605}
    <circle r="18" />
    <g transform="rotate({travel * 180 - 90})">
      <path d="M0 0V-13M-4 -8L0 -13L4 -8" fill="none" />
    </g>
    <circle r="2" fill="currentColor" />
  {:else if code === 1608}
    <path d="M0 -6V2" /><rect x="-19" y="-17" width="38" height="11" />
    <path
      d="M-20 15Q-16 1 0 1Q16 1 20 15Z"
      fill={active ? color : "var(--paper)"}
    />
  {:else if code >= 1609}
    <!-- Triangles point inwards: a motor takes pressure, a pump delivers it. -->
    <circle r="19" /><path d="M-6 -18H6L0 -9Z" />
    {#if code === 1610}<path d="M-6 18H6L0 9Z" />{/if}
    <text y="5">M</text>
  {:else if code === 1603 || code === 1604}
    {const x = $derived(-18 + travel * 36)}
    <rect x="-31" y="-10" width="62" height="24" />
    <rect x={x - 5} y="-10" width="10" height="24" fill="var(--dots)" />
    <rect x={x - 9} y="-17" width="18" height={code === 1604 ? 5 : 7} />
    {#if code === 1604}
      <text {x} y="7" style="font-size:9px">N</text>
    {/if}
  {:else}
    {const piston = $derived(-22 + travel * 18)}
    <rect x="-29" y="-13" width="46" height="26" />
    {#if code === 1601 || code === 1606}
      {@render spring(piston, 17)}
    {/if}
    <path d="M{piston} -13V13" stroke-width="3.5" />
    {#if code === 1606 || code === 1607}
      {const gap = $derived(10 - travel * 7)}
      <path d="M{piston} 0H20" />
      <path fill="none" d="M20 0L24 {-gap}H32M20 0L24 {gap}H32" />
    {:else}
      <path d="M{piston} 0H{piston + 41}" stroke-width="2.6" />
    {/if}
  {/if}
{:else if group === 17 || group === 18}
  {const h = $derived(i >= 21 ? 22 : 17)}
  {#if group === 18}
    <path
      d="M{-edge} {-h}L{-edge + 6} {-h - 5}H{edge + 6}V{h - 5}L{edge} {h}Z"
      fill="var(--dots)"
    />
    <path d="M{edge} {-h}L{edge + 6} {-h - 5}" />
  {/if}
  <rect
    x={-edge}
    y={-h}
    width={edge * 2}
    height={h * 2}
    rx="2"
    fill="var(--bar)"
    stroke-dasharray={i >= 21 ? "4 3" : undefined}
  />
  {#each pins as { x, y }}
    <circle
      cx={x}
      cy={Math.sign(y) * 12}
      r="2.2"
      stroke-width="1.2"
      fill="var(--dots)"
    />
  {/each}
  {#if i === 19}
    {#each top as x, k}
      <circle cx={x} r="5" fill={value & (1 << k) ? color : "var(--dots)"} />
    {/each}
  {:else if i === 16 || i === 17}
    <circle r="8" fill={active ? color : "var(--dots)"} />
    {#if i === 17}<path d="M-5.5 -5.5L5.5 5.5M5.5 -5.5L-5.5 5.5" />{/if}
  {:else if i === 18}
    <path d="M-7 -6H7L0 6ZM-7 6H7" fill={active ? color : "var(--dots)"} />
    <path fill="none" stroke-width="1.4" d="M10 -1L16 -7M13 -7H16V-4" />
  {:else if i === 20}
    <circle r="7" fill="var(--dots)" /><path d="M-5 5L5 -5" />
  {:else}<text y="5">{panel[i]}</text>{/if}
{:else if code === 1917 || code === 1918}
  {const flip = $derived(code === 1918 ? -1 : 1)}
  <path
    d="M{-edge} {-12 * flip}H{edge}L{edge - 12} {12 * flip}H{-edge + 12}Z"
  />
  {#each top as x}
    <path stroke-dasharray="3 3" stroke-width="1.4" d="M{x} -17V0M{x} 17V0" />
  {/each}
{:else if group === 19}
  {#if code === 1923}<rect
      x={-w / 2 + 1}
      y="-12"
      width={w - 2}
      height="24"
      rx="2"
    />{/if}
  {#each top as x}
    <path d="M{x} -17V17" />
    {#if code === 1919}<rect x={x - 7} y="-7" width="14" height="14" />
    {:else}<circle cx={x} r="7" />{/if}
    <path d="M{x - 4} 4L{x + 4} -4" />
  {/each}
{:else}
  <rect x={-edge} y="-17" width={edge * 2} height="34" rx="2" />
  <text y="5">{relays[code] ?? blocks[logic]}</text>
  {#if group === 12 && [3, 5, 6].includes(i)}<circle cy="20" r="3" />{/if}
{/if}
