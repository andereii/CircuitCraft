<script lang="ts">
  import { item } from "./model";
  import type { Memory } from "./bridge";
  import Contact, { bladeX, type Kind } from "./Contact.svelte";
  let {
    code,
    state,
    value = 0,
    wires,
    color,
  }: {
    code: number;
    state?: Memory;
    value?: number;
    wires: number;
    color: string;
  } = $props();
  const group = $derived(item(code).group);
  const i = $derived(code % 100);
  const form = $derived(
    group === 7
      ? (i - 1) % 4
      : group === 8
        ? i >= 17
          ? (i - 17) % 4
          : (i - 2) % 4
        : code === 907
          ? 3
          : (i - 1) % 2,
  );
  const contacts = $derived(
    (
      [
        [{ kind: "no", x: 0 }],
        [{ kind: "nc", x: 0 }],
        [
          { kind: "nc", x: -12 },
          { kind: "no", x: 12 },
        ],
        [{ kind: "change", x: code === 907 ? 12 : 0 }],
      ] satisfies { kind: Kind; x: number }[][]
    )[form],
  );
  // Sensors report conduction. The other contacts report actuation.
  const active = $derived(
    !!state && (group === 9 && form === 1 ? !state.Active : state.Active),
  );
  const tips = $derived(contacts.map((c) => c.x + bladeX(c.kind, active)));
  const last = $derived(Math.max(...tips));
  const head = $derived(tips[0] - 15);
</script>

{#snippet sensor()}
  {#if i >= 11}
    <rect x="-9" y="-9" width="18" height="18" rx="1" />
    <text y="4" style="font-size:11px">
      {["P", "P<", "θ"][Math.floor((i - 11) / 2)]}
    </text>
  {:else}
    <path d="M0 -10L10 0L0 10L-10 0Z" />
    {#if i <= 2}
      <path
        fill="none"
        stroke-width="1.5"
        d="M-6 2a2 3 0 0 1 4 0a2 3 0 0 1 4 0a2 3 0 0 1 4 0"
      />
    {:else if i <= 4}
      <path stroke-width="1.5" d="M-4 -2H4M-4 2H4" />
    {:else if i <= 6}
      <path fill="none" stroke-width="1.5" d="M-3 -4V0A3 3 0 0 0 3 0V-4" />
    {:else}
      <path
        fill="none"
        stroke-width="1.3"
        d="M-9 -17L-3 -10M-3 -14V-10H-7M0 -17L6 -10M6 -14V-10H2"
      />
    {/if}
  {/if}
{/snippet}
{#snippet selector()}
  <path
    fill="none"
    d="M{code === 815 ? -36 : -30} -5H{code === 815 ? -32 : -26}V9H{code === 815
      ? -28
      : -22}"
  />
{/snippet}

{#if code === 801}
  <circle r="16" /><circle r="11" fill={color} />
{:else if code === 814 || code === 815}
  {const ends = $derived(code === 814 ? [-12, 12] : [-24, 0, 24])}
  {const position = $derived(((value % 3) + 3) % 3)}
  {const end = $derived(
    code === 815 ? ends[position] : position ? ends[position - 1] : 0,
  )}
  {const tip = $derived(code === 814 && !position ? 9 : 17)}
  <path
    stroke-dasharray="3 3"
    d="M{code === 815 ? -32 : -26} 2H{(end * 19) / (tip + 17)}"
  />
  {@render selector()}
  <path d="M0 -17L{end} {tip}" />
  <circle cy="-17" r="2" />
  {#each ends as x}<circle cx={x} cy="17" r="2" />{/each}
{:else if code === 816}
  <path stroke-dasharray="3 3" d="M-26 2H12" />
  {@render selector()}
  <path d={active ? "M-12 -17L12 17M12 -17L-12 17" : "M-12 -17V17M12 -17V17"} />
  {#each [-12, 12] as x}
    <circle cx={x} cy="-17" r="2" /><circle cx={x} cy="17" r="2" />
  {/each}
{:else if code === 908}
  <rect x="-20" y="-17" width="40" height="34" rx="2" />
  <path
    fill="none"
    d="M-7 -11V11M-13 -5H-1L-7 5ZM-13 5H-1M4 0L12 -7M8 -7H12V-3M4 9L12 2M8 2H12V6"
  />
{:else if group === 9 && code !== 907 && wires === 3}
  <rect x="-27" y="-17" width="54" height="34" rx="2" />
  <g transform="translate(-13 {i === 9 || i === 10 ? 4 : 0}) scale(.9)">
    {@render sensor()}
  </g>
  <g transform="translate(14 0) scale(.65)">
    {#each contacts as contact}<Contact {...contact} {active} />{/each}
  </g>
{:else}
  {#if group === 7}
    {#if i > 4}
      {const on = $derived(i <= 8 || i >= 13)}
      {const off = $derived(i >= 9)}
      <!-- The arc trails the delayed movement like a parachute. -->
      <path d="M{head + 2} 0H{last}M{head + 2} 4H{last}" stroke-width="1.5" />
      {#if on}
        <path fill="none" d="M{head + 4} -6A8.5 8.5 0 0 0 {head + 4} 10" />
      {/if}
      {#if off}
        {const x = $derived(on ? head - 9 : head + 2)}
        <path fill="none" d="M{x} -6A8.5 8.5 0 0 1 {x} 10" />
        {#if on}<path
            d="M{x + 3} 0H{head + 2}M{x + 3} 4H{head + 2}"
            stroke-width="1.5"
          />{/if}
      {/if}
    {/if}
  {:else if group === 8}
    <path stroke-dasharray="3 3" d="M{head} 2H{last}" />
    {#if i <= 5}
      <path fill="none" d="M{head + 4} -5H{head}V9H{head + 4}" />
    {:else if i <= 9}
      <path d="M{head} -7Q{head - 13} 2 {head} 11Z" />
    {:else if i <= 13}
      <path fill="none" d="M{head - 4} -5H{head}V9H{head + 4}" />
    {:else if i <= 20}
      <circle cx={head - 3} cy="2" r="4" />
    {:else}
      <path fill="none" d="M{head} -9V-3H{head - 7}V7H{head}V13" />
    {/if}
  {:else if code === 907}
    <path stroke-dasharray="3 3" d="M-14 2H{last}" />
    <rect x="-34" y="-17" width="20" height="34" rx="2" />
    <path
      fill="none"
      stroke-width="1.5"
      d="M-30 0L-19 -7M-23 -7H-19V-3M-30 9L-19 2M-23 2H-19V6"
    />
  {:else}
    <path stroke-dasharray="3 3" d="M-13 2H{last}" />
    <g transform="translate(-23 2)">{@render sensor()}</g>
  {/if}
  {#each contacts as contact}<Contact {...contact} {active} />{/each}
{/if}
