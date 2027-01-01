<script lang="ts">
  import { t } from "./i18n";
  let {
    selected = $bindable(),
    running,
    zoom,
    label,
    ref,
  }: {
    selected: string;
    running: boolean;
    zoom: number;
    label: boolean;
    ref: string;
  } = $props();
</script>

<svg
  viewBox="0 0 660 640"
  class="drawing"
  style:transform={"scale(" + zoom / 100 + ")"}
  aria-label={$t("Ejemplo de arranque directo")}
>
  <defs>
    <circle id="pin" r="4" fill="var(--paper)" />
    <g id="pole">
      <use href="#pin" /><path d="M0 36V4" /><use href="#pin" y="40" />
    </g>
  </defs>
  <g
    text-anchor="middle"
    fill="currentColor"
    font-size="14"
    font-weight="600"
    letter-spacing="4"
  >
    <text x="172" y="44">{$t("POTENCIA")}</text><text x="466" y="44">
      {$t("MANDO")}
    </text>
  </g>
  <g
    stroke="currentColor"
    stroke-width="2"
    fill="none"
    stroke-linecap="round"
    stroke-linejoin="round"
  >
    {#each [118, 172, 226] as x, i}
      <g transform="translate({x} 0)">
        <text y="85" text-anchor="middle">L{i + 1}</text>
        <path
          class={[{ live: running }]}
          d="M0 105V188M0 228V310M0 350V425M0 469V508 L{(1 - i) * 21} {i === 1
            ? 512
            : 524}"
        />
        <use href="#pin" y="105" />
        <use href="#pole" y="188" /><path d="M0 201H-12V194" />
        <use href="#pin" y="310" /><use href="#pin" y="350" />
        <path d={running ? "M0 346V314" : "M0 346L-19 313"} />
        <path d="M0 425V441H11V453H0V469" />
        <use href="#pin" y="425" /><use href="#pin" y="469" />
      </g>
    {/each}
    <path stroke-dasharray="5 5" d="M91 210H226M91 330H226" />
    <path d="M91 425H253V469H91ZM145 425V469M199 425V469" />
    <circle cx="172" cy="563" r="52" />
    <text x="172" y="561" text-anchor="middle" style="font-size:31px">M</text>
    <text x="172" y="589" text-anchor="middle" style="font-size:22px">3 ∼</text>
    <text x="466" y="85" text-anchor="middle">L</text>
    <path
      class={[{ live: running }]}
      d="M466 105V181M466 221V280H388V327M466 280H544V327M544 375V420H388V375M466 420V500"
    />
    <path d="M466 540V598" />
    <use href="#pin" x="466" y="105" /><use href="#pole" x="466" y="181" />
    <path d="M466 200H480V193M384 330L367 371M361 350H352V341M352 350V359" />
    {#each [388, 544] as x}
      <use href="#pin" {x} y="327" /><use href="#pin" {x} y="375" />
    {/each}
    <path d={running ? "M544 331V371" : "M544 371L562 331"} />
    <g class={[{ live: running }]} fill="currentColor">
      <circle cx="466" cy="280" r="4" /><circle cx="466" cy="420" r="4" />
    </g>
    <rect x="425" y="500" width="82" height="40" />
    {#if label}<text x="466" y="526" text-anchor="middle">{ref}</text>{/if}
    <use href="#pin" x="466" y="598" /><text
      x="466"
      y="624"
      text-anchor="middle"
    >
      N
    </text>
    {#each [["QF1", 172, 208, 180, 64, 76, 214], ["KM1", 172, 330, 180, 66, 76, 336], ["F1", 172, 447, 180, 66, 76, 453], ["M1", 172, 563, 120, 120, 90, 570], ["S0", 466, 201, 54, 64, 429, 198], ["S1", 388, 351, 76, 72, 342, 348], ["13–14", 544, 351, 60, 72, 581, 348], ["Bobina", 466, 520, 104, 68, 0, 0]] as item}
      {const [id, x, y, w, h, tx, ty] = $derived(
        item as [string, number, number, number, number, number, number],
      )}
      <g
        role="button"
        tabindex="0"
        aria-label={$t(id)}
        onclick={() => (selected = id)}
        onkeydown={(e) => {
          if (e.key === "Enter") selected = id;
        }}
        class="part"
      >
        {#if tx && (label || !["KM1", "13–14"].includes(id))}
          <text x={tx} y={ty} text-anchor={id === "13–14" ? "start" : "end"}>
            {id === "KM1" || id === "13–14" ? ref : id}
            <tspan x={tx} dy="19">
              {id === "S0"
                ? $t("(Paro)")
                : id === "S1"
                  ? $t("(Marcha)")
                  : id === "13–14"
                    ? "13–14"
                    : ""}
            </tspan>
          </text>
        {/if}
        <rect
          x={x - w / 2}
          y={y - h / 2}
          width={w}
          height={h}
          fill="transparent"
          stroke={selected === id ? "var(--accent)" : "transparent"}
        />
        {#if selected === id}
          {#each [-1, 0, 1] as a}{#each [-1, 0, 1] as b}
              {#if a || b}<rect
                  x={x + (a * w) / 2 - 3.5}
                  y={y + (b * h) / 2 - 3.5}
                  width="7"
                  height="7"
                  fill="var(--paper)"
                  stroke="var(--accent)"
                />{/if}
            {/each}{/each}
        {/if}
      </g>
    {/each}
  </g>
</svg>

<style>
  .drawing {
    width: 100%;
    height: 100%;
    font:
      500 17px "Segoe UI",
      sans-serif;
  }
  text {
    fill: currentColor;
    stroke: none;
  }
  .live {
    stroke: var(--green);
    color: var(--green);
    stroke-width: 3.3;
  }
  .part {
    cursor: pointer;
  }
  .part:hover rect:first-of-type,
  .part:hover > rect {
    fill: var(--tint);
  }
</style>
