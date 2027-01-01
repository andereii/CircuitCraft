<script lang="ts" module>
  export type Kind = "no" | "nc" | "change";
  /** Blade position at the height of the mechanical link (y = 2). */
  export const bladeX = (kind: Kind, active: boolean) =>
    ({
      no: active ? 0 : -4.7,
      nc: active ? 7.5 : 2.8,
      change: active ? 6.7 : -6.7,
    })[kind];
</script>

<script lang="ts">
  let {
    kind,
    active = false,
    x = 0,
  }: { kind: Kind; active?: boolean; x?: number } = $props();
</script>

<!-- Actuation moves every blade to the right, as the pushed link does. -->
<g transform="translate({x} 0)">
  {#if kind === "change"}
    <path d={active ? "M0 -17L12 17" : "M0 -17L-12 17"} />
    <circle cy="-17" r="2" />
    <circle cx="-12" cy="17" r="2" /><circle cx="12" cy="17" r="2" />
  {:else}
    {#if kind === "nc"}
      <path fill="none" d="M0 -17V-11H7" />
      <path d={active ? "M0 17L13 -9" : "M0 17L6 -15"} />
    {:else}
      <path d={active ? "M0 17V-17" : "M0 17L-9 -12"} />
    {/if}
    <circle cy="-17" r="2" /><circle cy="17" r="2" />
  {/if}
</g>
