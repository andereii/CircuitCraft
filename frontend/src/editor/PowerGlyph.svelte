<script lang="ts">
  import { item } from "./model";
  import type { Memory } from "./bridge";
  let {
    code,
    state,
    w,
    top,
    bottom,
    labels,
  }: {
    code: number;
    state?: Memory;
    w: number;
    top: number[];
    bottom: number[];
    labels: string[];
  } = $props();
  const group = $derived(item(code).group);
  const i = $derived(code % 100);
  const active = $derived(state?.Active ?? false);
  const ac = "∿";
  const converters: Record<number, [string, string]> = {
    115: ["3∿", "3∿"],
    117: [ac, "="],
    118: [ac, "="],
    119: ["3∿", "="],
    607: ["1∿", "3∿"],
    608: ["3∿", "3∿"],
    610: ["1∿", "="],
    611: ["1∿", "= + F"],
    612: ["3∿", "="],
    613: ["3∿", "= + F"],
  };
  const controllers: Record<number, string> = {
    605: "RUN",
    606: "REV",
    609: "CTRL ∿",
    614: "CTRL =",
    615: "STEP",
    616: "2 CLK",
    617: "CLK/DIR",
  };
  const left = $derived(Math.min(...top));
  const right = $derived(Math.max(...top));
  const hasContacts = $derived(
    (group === 2 && i >= 6) ||
      (group === 3 && i !== 8 && i < 14) ||
      group === 4,
  );
  const residual = $derived(code === 306 || code === 307);
  // Breakers with a release in the lower half use a shorter blade.
  const pivot = $derived(residual || (group === 3 && i >= 9) ? 4 : 17);
  const link = $derived((pivot - 9) / 2 + 1);
</script>

{#if code === 103 || code === 113}
  {#if code === 103}<circle cy="5" r="14" />{/if}
  <path d="M0 {code === 103 ? -9 : -2}V2M-9 2H9M-6 7H6M-2.5 12H2.5" />
{:else if code <= 112}
  {const side = $derived(code === 102 ? 1 : -1)}
  {#each code === 102 ? top : bottom as x, k}
    <path d="M{x - 6} 0H{x + 6}" stroke-width="3" />
    <text {x} y={side < 0 ? -7 : 16} style="font-size:12px">{labels[k]}</text>
  {/each}
{:else if code === 114}
  <path
    fill="none"
    d="M-12 -17V-9a4 4 0 0 0 8 0a4 4 0 0 0 8 0a4 4 0 0 0 8 0V-17M-12 17V9a4 4 0 0 1 8 0a4 4 0 0 1 8 0a4 4 0 0 1 8 0V17M-14 -1.5H14M-14 1.5H14"
  />
{:else if code === 116}
  <path d="M0 -17V17M-10 -9H10L0 8ZM-10 8H10" />
{:else if code === 120}
  <path d="M-15 -4H15" /><path d="M-8 4H8" stroke-width="4" />
  <text x="21" y="-6">+</text><text x="21" y="14">−</text>
{:else if code === 121}
  <circle r="19" /><circle r="13" />
  <path d="M0 -13V-9M0 13V9" />
  <circle cx="-6" r="2" fill="currentColor" />
  <circle cx="6" r="2" fill="currentColor" />
{:else if converters[code]}
  {const edge = $derived(w / 2 - 6)}
  <rect x={-edge} y="-17" width={edge * 2} height="34" rx="2" />
  {#if code === 117}
    <path d="M-7 -7L7 0L-7 7ZM7 -7V7" />
    <text x={-edge + 9} y="5">∿</text><text x={edge - 9} y="5">=</text>
  {:else}
    <path d="M{-edge + 1} 16L{edge - 1} -16" />
    <text x={-edge / 2} y="-4" style="font-size:12px">
      {converters[code][0]}
    </text>
    <text x={edge / 2} y="13" style="font-size:12px">
      {converters[code][1]}
    </text>
  {/if}
{:else if controllers[code] || code === 604}
  <rect x={-w / 2 + 6} y="-17" width={w - 12} height="34" rx="2" />
  {#if code === 604}
    <path fill="none" d="M-22 9H-14L8 -8H22" />
  {:else}<text y="5">{controllers[code]}</text>{/if}
{:else if group === 2 && i <= 5}
  {#each top as x}
    <rect x={x - 5} y="-13" width="10" height="26" />
    <path d="M{x} -17V17" />
    {#if state?.Fault}<path
        d="M{x - 8} -7L{x + 8} 7M{x + 8} -7L{x - 8} 7"
      />{/if}
  {/each}
{:else if code === 308}
  <rect x={-w / 2 + 2} y="-17" width={w - 4} height="34" />
  {#each top as x}
    <path fill="none" d="M{x} -17V-8H{x + 8}V7H{x}V17" />
    {#if x < right}<path d="M{x + 12} -17V17" stroke-width="1.2" />{/if}
  {/each}
{:else if code === 314 || code === 315}
  <path fill="none" d="M{left} 14H{right}M0 14V17" />
  {#each top as x}
    <path d="M{x} -17V14" />
    <rect x={x - 5} y="-12" width="10" height="20" />
    <path fill="none" d="M{x - 9} 7H{x - 6}L{x + 8} -11" />
  {/each}
{:else if hasContacts}
  {#if code === 410}
    <path stroke-dasharray="4 3" d="M-28 0H28" />
    <path d="M-9 -7H9L0 8Z" />
  {:else}
    {const mid = $derived(active ? 0 : -5)}
    {#if top.length > 1}
      <path stroke-dasharray="3 3" d="M{left + mid} {link}H{right + mid}" />
    {/if}
    {#if residual}
      <path
        stroke-dasharray="3 3"
        fill="none"
        d="M{left - 9} 11H{left - 12}V{link}H{left + mid}"
      />
      <ellipse rx={right + 9} ry="4" cy="11" fill="none" />
    {/if}
    {#each top as x}
      <g transform="translate({x} 0)">
        {#if pivot < 17}<path d="M0 {pivot}V17" />{/if}
        {#if group === 2}
          <path d="M-5 -14H5M0 -17V-14" />
          <g transform="rotate({active ? 0 : -19} 0 17)">
            <path d="M0 17V-14" />
            <rect x="-4" y="-7" width="8" height="17" />
            <path d="M0 -7V10" />
          </g>
        {:else}
          <path d={active ? `M0 ${pivot}V-17` : `M0 ${pivot}L-10 -9`} />
          {#if group === 4 && i <= 5}
            <path fill="none" d="M0 -17V-10M0 -18A4 4 0 0 0 0 -10" />
          {:else if group === 4}
            <path d="M-5 -17H5" /><circle cy="-13" r="2.5" />
          {:else if residual}
            <circle cy="-15" r="2" />
          {:else}
            <path d="M0 -17V-12M-4 -16L4 -8M4 -16L-4 -8" />
          {/if}
        {/if}
        {#if group === 3 && i >= 9}
          <rect x="-8" y="4" width="16" height="13" />
          <path fill="none" stroke-width="1.5" d="M0 4V7H4V13H0V17" />
        {:else}<circle cy={pivot} r="2" />{/if}
      </g>
    {/each}
  {/if}
{:else if code === 601 || code === 602}
  {#each top as x}
    <rect x={x - 5} y="-17" width="10" height="34" />
  {/each}
{:else if code === 603}
  {#each [0, 2, 4] as k}
    {const x = $derived(bottom[k])}
    {const tap = $derived(bottom[k + 1])}
    <path d="M{x} 0H{tap}V17" fill="none" />
    <path
      fill="none"
      d="M{x} -17V-12a3 3 0 0 1 0 6a3 3 0 0 1 0 6a3 3 0 0 1 0 6a3 3 0 0 1 0 6V17"
    />
    <circle cx={x} r="1.6" fill="currentColor" stroke="none" />
  {/each}
{:else if code === 513}
  <circle r="11" />
  <path
    fill="none"
    stroke-width="4"
    d="M-12 -10A15.6 15.6 0 0 0 -12 10M12 -10A15.6 15.6 0 0 1 12 10"
  />
{:else}
  <circle r="21" />
  {#if code === 508}<circle r="17.5" stroke-width="1.4" />{/if}
  <text y="2" style="font-size:17px">M</text>
  {#if i >= 11}
    <path fill="none" stroke-width="1.5" d="M-9 14H-4V10H1V6H6" />
  {:else}
    <text y="14" style="font-size:10px">
      {i >= 9 ? "=" : i >= 3 && i <= 5 ? "1∿" : "3∿"}
    </text>
  {/if}
{/if}
