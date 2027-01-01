<script lang="ts">
  import { item } from "./model";
  import type { Memory } from "./bridge";
  import { isJunction, lead, span, TERMINAL_Y, terminal } from "./terminals";
  import BlockGlyph from "./BlockGlyph.svelte";
  import ControlGlyph from "./ControlGlyph.svelte";
  import PowerGlyph from "./PowerGlyph.svelte";
  let {
    code,
    labels = item(code).pins,
    state,
    value,
    w = span(code, labels.length),
    reach = TERMINAL_Y,
    color = "var(--green)",
    mark = "",
  }: {
    code: number;
    labels?: string[];
    state?: Memory;
    value?: number;
    /** Narrower than the real span only in the library, which has no terminals. */
    w?: number;
    reach?: number;
    color?: string;
    mark?: string;
  } = $props();
  const group = $derived(item(code).group);
  const n = $derived(labels.length);
  const pins = $derived(
    labels.map((_, i) => {
      const { x, y } = terminal(code, n, i);
      return { x: (x * w) / span(code, n), y };
    }),
  );
  const side = (sign: number) =>
    pins
      .filter(({ y }) => Math.sign(y) === sign)
      .map(({ x }) => x)
      .sort((a, b) => a - b);
  const top = $derived(side(-1));
  const bottom = $derived(side(1));
</script>

<g
  fill="var(--paper)"
  stroke="currentColor"
  stroke-width="1.9"
  stroke-linejoin="round"
  stroke-linecap="round"
>
  {#if !isJunction(code)}
    {#each pins as pin}
      <path fill="none" data-lead d={lead(code, n, pin, reach)} />
    {/each}
  {/if}
  {#if group <= 6 && code !== 514}
    <PowerGlyph {code} {state} {w} {top} {bottom} {labels} />
  {:else if group >= 7 && group <= 9}
    <ControlGlyph {code} {state} {value} wires={n} {color} />
  {:else}
    <BlockGlyph
      {code}
      {state}
      {value}
      {w}
      {top}
      {bottom}
      {pins}
      {color}
      {mark}
    />
  {/if}
</g>

<style>
  g :global(text) {
    fill: currentColor;
    stroke: none;
    text-anchor: middle;
    font-size: 13px;
    font-weight: 600;
  }
</style>
