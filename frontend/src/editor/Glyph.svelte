<script lang="ts">
  import { item } from "./model";
  import type { Memory } from "./bridge";
  let {
    code,
    state,
    w = 66,
    color = "var(--green)",
  }: { code: number; state?: Memory; w?: number; color?: string } = $props();
  const group = $derived(item(code).group);
  const i = $derived(code % 100);
  const active = $derived(state?.Active ?? false);
  const nc = $derived(
    group === 7
      ? (i - 1) % 4 === 1
      : group === 8
        ? [3, 7, 11, 18, 22].includes(i)
        : group === 9
          ? i % 2 === 0
          : code === 1302,
  );
  const tag = $derived(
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
      "LD",
      "E",
      "I/O",
      "A",
      "2D",
      "3D",
      "X",
    ][group],
  );
  const logic = [
    "",
    "&",
    "≥1",
    "1̅",
    "=1",
    "!&",
    "!≥1",
    "RS",
    "÷2",
    "TON",
    "TP",
    "TOF",
    "BLK",
    "CLK",
    "CTU",
    "CTUD",
    "4b",
    "4b ×2",
    "±4b",
    "BCD",
    "0/1",
    "Q",
    "7SEG",
    "BCD",
    "LED",
    "SET",
    "＋",
    "●",
  ];
  const ladder = ["", "| |", "|/|", "↑", "↓", "1st", "( )", "(S)", "(R)"];
  const graf = [
    "",
    "▣",
    "□",
    "─",
    "ACT",
    "OR",
    "∨",
    "⋁",
    "AND",
    "═",
    "═",
    "↓",
    "IN",
    "OUT",
    "M",
  ];
  const power = [
    "",
    "R",
    "3R",
    "3T",
    "SS",
    "RUN",
    "REV",
    "1∿3",
    "3∿3",
    "Hz",
    "1∿=",
    "1∿F",
    "3∿=",
    "3∿F",
    "V=",
    "M→",
    "CLK²",
    "DIR",
  ];
  const text = $derived(
    group === 12
      ? logic[i]
      : group === 13
        ? i < 9
          ? ladder[i]
          : i < 18
            ? logic[i - 2]
            : i === 18
              ? "+"
              : "−"
        : group === 14
          ? graf[i]
          : group === 15
            ? i === 17
              ? "UNO"
              : i === 1
                ? "PC I"
                : i === 2
                  ? "PC Q"
                  : i === 12
                    ? "DI"
                    : i === 13
                      ? "DO"
                      : "PLC"
            : group === 11
              ? [
                  "",
                  "SSR=",
                  "SSR∿",
                  "SSR",
                  "⇄",
                  "3ΦN",
                  "3Φ",
                  "↻N",
                  "↻",
                  "U>",
                  "3U>",
                  "1NO",
                  "SPDT",
                ][i]
              : group === 6
                ? power[i]
                : tag,
  );
</script>

<g
  fill="var(--paper)"
  stroke="currentColor"
  stroke-width="1.9"
  stroke-linejoin="round"
  stroke-linecap="round"
>
  {#if (group === 1 && i <= 13) || code === 120 || code === 1318 || code === 1319}
    {#if code === 103 || code === 113}<path
        d="M0 -18V4 M-17 4H17 M-10 10H10 M-4 16H4"
      />
    {:else if i === 20}<path d="M0 -22V-5M-16 -5H16M-8 4H8M0 4V22" />
    {:else if i <= 13}
      {const labels = $derived(item(code).pins)}
      {#each labels as label, n}
        <g
          transform="translate({(n - (labels.length - 1) / 2) *
            Math.min(24, (w - 6) / labels.length)} 0)"
        >
          <text style="font-size:10px" y="-9">{label}</text>
          <circle r="3" cy="1" /><path d="M0 4V18" />
        </g>
      {/each}
    {:else}<circle r="17" /><text y="5">{i === 18 ? "+" : "−"}</text>{/if}
  {:else if code === 801}<circle r="16" fill={color} /><circle
      r="12"
      fill="none"
    />
  {:else if code === 116}<path
      d="M0 -22V-10M-12 -10H12L0 10ZM-12 10H12M0 10V22"
    />
  {:else if group === 1}<rect
      x="-24"
      y="-17"
      width="48"
      height="34"
      rx="2"
    /><path d="M-24 17L24 -17" /><text x="-12" y="-3">∿</text><text
      x="12"
      y="12"
    >
      {i <= 15 ? "∿" : "="}
    </text>
  {:else if group === 2 || group === 3 || (group === 4 && i < 10)}
    {const poles = $derived(
      Math.min(4, Math.max(1, Math.floor(item(code).pins.length / 2))),
    )}
    {#each Array(poles) as _, k}
      <g
        transform="translate({(k - (poles - 1) / 2) *
          Math.min(24, (w - 12) / poles)} 0)"
      >
        {#if group === 2 || code === 308}
          <rect x="-5" y="-16" width="10" height="32" /><path
            d={state?.Fault ? "M-5 -5L6 5M6 -5L-5 5" : "M0 -20V20"}
          />
        {:else}
          <path d={active ? "M0 13V-13" : "M0 13L-10 -12"} /><circle
            cy="-15"
            r="2"
          /><circle cy="15" r="2" />
          {#if group === 3}<path d="M0 -7H7V-13" />{/if}
        {/if}
      </g>
    {/each}
    {#if poles > 1}<path
        stroke-dasharray="3 4"
        d="M{-w / 2 + 3} 0H{w / 2 - 3}"
      />{/if}
  {:else if code === 410}<path
      d="M-22 0H22M-14 -9V9M14 -9V9"
      stroke-dasharray="4 3"
    />
  {:else if code === 601 || code === 602}
    {#each code === 601 ? [0] : [-18, 0, 18] as x}<rect
        x={x - 5}
        y="-19"
        width="10"
        height="38"
      />{/each}
  {:else if group === 5 && i < 14}<circle r="21" /><text
      y="3"
      style="font-size:19px"
    >
      {i === 13 ? "B" : "M"}
    </text><text y="16" style="font-size:10px">
      {i >= 11 ? "STEP" : i >= 9 ? "=" : i >= 3 && i <= 5 ? "∿" : "3∿"}
    </text>
  {:else if code === 814 || code === 815 || code === 816}
    <path
      d={active ? "M-12 -17L12 17M12 -17L-12 17" : "M-12 -17V17M12 -17V17"}
    />
  {:else if group === 7 || group === 8 || group === 9}
    {const dual = $derived(item(code).pins.length === 4)}
    {const change = $derived(item(code).pins.length === 3)}
    {#if change}
      <path d={active ? "M0 -17L12 17" : "M0 -17L-12 17"} /><circle
        cy="-17"
        r="2"
      /><circle cx="-12" cy="17" r="2" /><circle cx="12" cy="17" r="2" />
    {:else}
      {#each dual ? [-12, 12] : [0] as x}
        <g transform="translate({x} 0)">
          <path
            d={active !== (dual ? x < 0 : nc) ? "M0 16V-16" : "M0 16L10 -13"}
          /><circle cy="-17" r="2" /><circle cy="17" r="2" />
        </g>
      {/each}
    {/if}
    {#if group === 8}<path
        d={i >= 6 && i <= 9
          ? "M-5 0H-19M-19 -10Q-31 0 -19 10Z"
          : "M-4 0H-19M-19 -9V9"}
      />
    {:else if group === 9}<path d="M-24 0L-14 -9L-4 0L-14 9Z" />
    {:else if i > 4}<text x="-20" y="5">t</text>{/if}
  {:else if group === 10 && i <= 11}
    <rect
      x="-25"
      y="-15"
      width="50"
      height="30"
      fill={active ? "var(--tint)" : "var(--paper)"}
    />
    <text y="5">
      {["", "", "RS", "↕", "Y", "TON", "TOF", "T±", "BLK", "CLK", "◷", "CT"][i]}
    </text>
  {:else if code === 1012 || code === 1013 || code === 1221}
    <circle r="17" fill={active ? color : "var(--paper)"} /><path
      d="M-12 -12L12 12M12 -12L-12 12"
    />
  {:else if group === 10}<path
      d="M-19 -7H-11L3 -18V18L-11 7H-19Z M10 -9Q18 0 10 9 M16 -15Q30 0 16 15"
    />
  {:else if code === 1608}
    <path
      d="M0 -22V-3Q-15 0 -20 14H20Q15 0 0 -3"
      fill={active ? color : "var(--paper)"}
    />
  {:else if code === 1605}
    <circle r="16" /><path
      transform="rotate({(state?.Position ?? 200) * 0.18})"
      d="M0 0L20 -12M20 -12L15 -4"
    />
  {:else if group === 16 || code === 514}
    {#if code >= 1609}<circle r="19" /><path d="M-18 0L-6 -6V6Z" /><text y="4">
        M
      </text>
    {:else}<rect x="-29" y="-13" width="40" height="26" /><path
        d="M{-24 + (state?.Position ?? 300) / 33} -12v24m0 -12h40"
      />
      {#if code === 1606 || code === 1607}<path
          d="M14 -7H24V-16M14 7H24V16"
        />{/if}{/if}
  {:else if group === 17 || group === 18}
    {#if i >= 21}<rect
        x={-w / 2 + 3}
        y="-24"
        width={w - 6}
        height="48"
        stroke-dasharray="4 3"
      />{/if}
    {#if group === 18}<path
        d="M-20 -16L-13 -23H25V14L18 21V-16Z"
        fill="var(--dots)"
      />{/if}
    <rect
      x="-20"
      y="-16"
      width="38"
      height="37"
      rx="2"
      fill="var(--bar)"
    /><path d="M-14 -11H12M-14 15H12" />
    {#if i >= 16 && i <= 19}<circle
        r="8"
        cy="2"
        fill={active ? color : "var(--dots)"}
      />{:else}<text x="-1" y="7">
        {[
          "",
          "M",
          "YΔ",
          "Q",
          "Δ",
          "QF",
          "FR",
          "S",
          "QS",
          "KM",
          "K",
          "t+",
          "t−",
          "K",
          "KT",
          "K1",
          "S",
          "H",
          "D",
          "S",
          "X",
          "S",
          "M",
          "L",
        ][i]}
      </text>{/if}
  {:else if group === 15}
    <rect x={-w / 2 + 4} y="-20" width={w - 8} height="40" rx="3" /><text y="4">
      {text}
    </text>
    {#each item(code).pins as _, index}
      <circle
        cx={(((index % 8) - 3.5) * (w - 18)) / 8}
        cy={index < 8 ? -12 : 12}
        r="1.7"
        stroke="none"
        fill={(state?.Bits ?? 0) & (1 << index) ? color : "var(--dots)"}
      />
    {/each}
  {:else if code === 1223 || code === 1224}
    <rect x="-16" y="-22" width="32" height="44" rx="3" />
    {#each ["M-7 -16H7", "M10 -13V-3", "M10 3V13", "M-7 16H7", "M-10 3V13", "M-10 -13V-3", "M-7 0H7", "M13 17h1"] as path, k}
      <path
        d={path}
        stroke-width="3"
        stroke={(state?.Bits ?? 127) & (1 << k) ? color : "var(--dots)"}
      />{/each}
  {:else if group === 19 || code === 1226 || code === 1227 || (code >= 1320 && code <= 1321)}
    {#if code === 1911 || code === 1227}<circle r="5" fill="currentColor" />
    {:else if i >= 17 && group === 19}<rect
        x="-16"
        y="-9"
        width="32"
        height="18"
        rx={i === 19 ? 0 : 8}
      /><circle r="5" />
    {:else}<path
        d="M-24 12H0V-12H24"
        fill="none"
        stroke-width={i < 5 ? i : 2}
      />{/if}
  {:else}
    <rect x={-w / 2 + 6} y="-18" width={w - 12} height="36" rx="2" />
    <text y="5">{text}</text>
  {/if}
</g>

<style>
  text {
    fill: currentColor;
    stroke: none;
    text-anchor: middle;
    font-size: 13px;
    font-weight: 600;
  }
</style>
