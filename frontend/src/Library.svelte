<script lang="ts">
  import { Search, ChevronDown } from "@lucide/svelte";
  import { t, language } from "./i18n";
  import { groups, catalog } from "./editor/model";
  import Glyph from "./editor/Glyph.svelte";
  import { span } from "./editor/terminals";
  import type { Workspace } from "./editor/workspace.svelte";
  let { w }: { w: Workspace } = $props();
  let query = $state("");
  const clean = (v: string) =>
    v
      .toLowerCase()
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "");
  const visible = $derived(
    catalog.filter(
      (i) =>
        clean([i.es, i.en, ...groups[i.group - 1]].join(" ")).includes(
          clean(query.trim()),
        ) ||
        i.group + "." + i.index === query.trim() ||
        (i.code === 1012 &&
          "piloto senalizacion".includes(clean(query.trim()))),
    ),
  );
</script>

<h2>{$t("Componentes")} <small>{visible.length}</small></h2>
<div class="search">
  <Search size={16} /><input
    type="search"
    placeholder={$t("Buscar componente")}
    bind:value={query}
  />
</div>
{#each groups as pair, index}
  {const list = $derived(visible.filter((row) => row.group === index + 1))}
  {#if list.length}
    <details open={!!query || [0, 7, 9].includes(index)}>
      <summary>
        <ChevronDown size={15} />{pair[$language === "es" ? 0 : 1]}<small>
          {list.length}
        </small>
      </summary>
      <div class="tiles grid gap-2 p-3">
        {#each list as row (row.code)}
          <button
            data-code={row.code}
            class={{ active: w.palette === row.code }}
            title={row.group + "." + row.index + " · " + row[$language]}
            onclick={() => w.pick(row.code)}
            draggable="true"
            ondragstart={(e) => {
              e.dataTransfer?.setData(
                "application/x-circuitcraft",
                String(row.code),
              );
              w.pick(row.code);
            }}
          >
            {const size = $derived(
              Math.min(120, span(row.code, row.pins.length)),
            )}
            <svg aria-hidden="true" viewBox="{-size / 2 - 3} -28 {size + 6} 56">
              <Glyph code={row.code} w={size} reach={27} />
            </svg>
            <span>{row[$language]}</span>
          </button>
        {/each}
      </div>
    </details>
  {/if}
{/each}
{#if !visible.length}<p class="p-4">{$t("Sin resultados")}</p>{/if}

<style>
  .tiles {
    grid-template-columns: repeat(auto-fit, minmax(min(74px, 100%), 1fr));
  }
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
  small {
    margin-left: auto;
    font-weight: 400;
  }
  details:not([open]) summary :global(svg) {
    transform: rotate(-90deg);
  }
  button {
    font-size: 12px;
    display: flex;
    flex-direction: column;
    gap: 5px;
    line-height: 1.25;
    padding: 0;
    align-items: center;
    white-space: normal;
    overflow-wrap: anywhere;
    text-align: center;
  }
  button span {
    width: 100%;
  }
  button svg {
    width: 100%;
    height: clamp(50px, 7vh, 76px);
    padding: 5px;
    background: var(--field);
    border: 1px solid var(--line);
    border-radius: 6px;
    pointer-events: none;
  }
  button:hover svg {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
