<script lang="ts">
  import { t } from "./i18n";
  import { Search, ChevronDown } from "@lucide/svelte";
  let { pick }: { pick: (name: string) => void } = $props();
  let query = $state("");
  const groups = [
    ["Alimentación", ["Fuente CA", "Fuente CC", "Red trifásica"]],
    ["Maniobra", ["Pulsador NA", "Pulsador NC", "Bobina"]],
    ["Receptores", ["Motor trifásico", "Lámpara", "Resistencia"]],
    ["Protecciones", ["Fusible", "Interruptor", "Relé térmico"]],
  ] as const;
  const paths = [
    "M13 25Q19 10 25 25T37 25",
    "M15 22H35M20 28H30",
    "M9 15V48M25 15V48M41 15V48",
    "M2 31H12M38 31H48M13 21H37M25 21V9",
    "M2 31H12M38 31H48M12 31L40 21M25 25V9",
    "M25 2V14M6 14H44V36H6ZM25 36V48",
    "",
    "M14 14L36 36M14 36L36 14",
    "M1 25H10M10 18H40V32H10ZM40 25H49",
    "M25 2V48M18 11H32V39H18Z",
    "M25 2V10M25 40V48M25 40L12 12M19 15L31 5",
    "M25 2V20H33V30H25V48M10 11H40V39H10Z",
  ];
  const clean = (s: string) =>
    s
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .toLowerCase();
</script>

<h2>{$t("Componentes")}</h2>
<div class="search">
  <Search size={16} /><input
    placeholder={$t("Buscar componente")}
    type="search"
    bind:value={query}
  />
</div>
{#each groups as [name, items], i}
  {#if items.some( (item) => clean($t(name) + " " + $t(item)).includes(clean(query)) )}
    <details open>
      <summary><ChevronDown size={15} />{$t(name)}</summary>
      <div class="grid grid-cols-3 gap-2 p-3">
        {#each items as item, j}
          {const k = $derived(i * 3 + j)}
          {#if clean($t(name) + " " + $t(item)).includes(clean(query))}
            <button onclick={() => pick(item)}>
              <svg
                viewBox="0 0 50 50"
                fill="none"
                stroke="currentColor"
                stroke-width="1.7"
              >
                {#if [0, 1, 6, 7].includes(k)}<circle
                    cx="25"
                    cy="25"
                    r="16"
                  /><path d="M25 1V9M25 41V49" />{/if}
                {#if k === 6}<text
                    x="25"
                    y="30"
                    text-anchor="middle"
                    fill="currentColor"
                    stroke="none"
                    font-size="16"
                  >
                    M
                  </text>{/if}
                {#if k === 2}{#each [9, 25, 41] as x, n}<text
                      {x}
                      y="10"
                      text-anchor="middle"
                      fill="currentColor"
                      stroke="none"
                      font-size="10"
                    >
                      L{n + 1}
                    </text><circle cx={x} cy="15" r="2.5" />{/each}{/if}
                <path d={paths[k]} />
                {#if k === 3 || k === 4}<circle
                    cx="12"
                    cy="31"
                    r="3"
                    fill="var(--panel)"
                  /><circle cx="38" cy="31" r="3" fill="var(--panel)" />{/if}
              </svg>{$t(item)}
            </button>
          {/if}
        {/each}
      </div>
    </details>
  {/if}
{/each}
{#if !groups.some( ([name, items]) => items.some( (item) => clean($t(name) + " " + $t(item)).includes(clean(query)) ) )}<p
    class="p-4"
  >
    {$t("Sin resultados")}
  </p>{/if}

<style>
  .search {
    position: relative;
    margin: 12px;
  }
  .search :global(svg) {
    position: absolute;
    top: 9px;
    left: 10px;
  }
  input {
    padding-left: 32px;
  }
  summary {
    display: flex;
    align-items: center;
    gap: 6px;
    font-weight: 600;
    background: var(--bar);
    padding: 8px 12px;
    border-block: 1px solid var(--line);
    cursor: pointer;
  }
  details:not([open]) summary :global(svg) {
    transform: rotate(-90deg);
  }
  button {
    font-size: 12px;
    white-space: normal;
    overflow-wrap: anywhere;
    text-align: center;
    display: flex;
    flex-direction: column;
    gap: 5px;
    line-height: 1.25;
    padding: 0;
    align-items: center;
  }
  button svg {
    width: 100%;
    height: clamp(52px, 8.4vh, 87px);
    padding: 9px;
    background: var(--field);
    border: 1px solid var(--line);
    border-radius: 6px;
  }
  button:hover svg {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
