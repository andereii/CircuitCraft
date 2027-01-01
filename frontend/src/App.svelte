<script lang="ts">
  import { onMount } from "svelte";
  import {
    Zap,
    MousePointer2,
    Hand,
    Slash,
    Type,
    Grid3X3,
    Settings,
    Pause,
    Play,
    Square,
    Plus,
    Minus,
    X,
    LocateFixed,
    Undo2,
    Redo2,
    RotateCw,
    Sun,
    Moon,
    PanelLeft,
    PanelRight,
    Maximize,
    Activity,
  } from "@lucide/svelte";
  import Diagram from "./Diagram.svelte";
  import Library from "./Library.svelte";
  let theme = $state(localStorage.theme || "Sistema"),
    auto = $state(localStorage.auto === "true"),
    accent = $state(""),
    system = $state(matchMedia("(prefers-color-scheme:dark)").matches);
  let dark = $derived(theme === "Sistema" ? system : theme === "Oscuro");
  $effect(() => {
    localStorage.theme = theme;
    localStorage.auto = String(auto);
  });
  onMount(() => {
    const media = matchMedia("(prefers-color-scheme:dark)");
    const update = () => (system = media.matches);
    async function read() {
      try {
        const s = await (await fetch("/accent.txt")).text();
        accent = /^#[a-f0-9]{6}$/i.test(s) ? s : "";
      } catch {
        accent = "";
      }
    }
    read();
    const timer = setInterval(() => {
      if (auto && !document.hidden) read();
    }, 2500);
    media.addEventListener("change", update);
    return () => {
      clearInterval(timer);
      media.removeEventListener("change", update);
    };
  });
  let selected = $state("Bobina"),
    ref = $state("KM1"),
    label = $state(true),
    voltage = $state("230 V CA");
  let zoom = $state(100),
    grid = $state(true),
    left = $state(true),
    right = $state(true),
    tool = $state("Seleccionar"),
    mode = $state("En simulación");
  let menu = $state(""),
    modal = $state(""),
    dialog: HTMLDialogElement,
    example = $state(true),
    project = $state("Sin título"),
    draft = $state(""),
    notice = $state("");
  let dx = $state(0),
    dy = $state(0);
  const names: Record<string, string> = {
    Bobina: "Bobina de contactor",
    KM1: "Contactor de potencia",
    "13–14": "Contacto auxiliar NA",
    M1: "Motor trifásico",
    F1: "Relé térmico",
    QF1: "Interruptor tripolar",
    S0: "Pulsador de paro",
    S1: "Pulsador de marcha",
  };
  const menus: Record<string, string[]> = {
    Archivo: ["Nuevo proyecto", "Abrir ejemplo", "Exportar"],
    Editar: ["Preferencias"],
    Ver: [
      "Componentes",
      "Propiedades",
      "Rejilla",
      "Ajustar vista",
      "Diagnóstico",
    ],
    Insertar: ["Biblioteca", "Cable", "Texto"],
    Simulación: ["Iniciar", "Pausar", "Detener"],
    Ayuda: ["Atajos de teclado", "Acerca de CircuitCraft"],
  };
  function show(title: string) {
    menu = "";
    modal = title;
    dialog.showModal();
  }
  function fit() {
    zoom = 100;
    dx = dy = 0;
  }
  function run(action: string) {
    menu = "";
    switch (action) {
      case "Abrir ejemplo":
        example = true;
        selected = "Bobina";
        mode = "En simulación";
        fit();
        break;
      case "Biblioteca":
        left = true;
        break;
      case "Componentes":
        left = !left;
        break;
      case "Propiedades":
        right = !right;
        break;
      case "Rejilla":
        grid = !grid;
        break;
      case "Ajustar vista":
        fit();
        break;
      case "Iniciar":
      case "Pausar":
      case "Detener":
        if (example)
          mode =
            action === "Iniciar"
              ? "En simulación"
              : action === "Pausar"
                ? "En pausa"
                : "Edición";
        break;
      case "Cable":
      case "Texto":
        pick(action);
        break;
      default:
        show(action);
    }
  }
  function pick(name: string) {
    tool = name;
    notice = ["Seleccionar", "Mover"].includes(name)
      ? ""
      : name + " · Inserción pendiente";
  }
  function changeZoom(n: number) {
    zoom = Math.min(250, Math.max(40, zoom + n));
  }
  function key(e: KeyboardEvent) {
    if (
      dialog.open ||
      e.target instanceof HTMLInputElement ||
      e.target instanceof HTMLSelectElement
    )
      return;
    if (e.key === "Escape") {
      menu = "";
      pick("Seleccionar");
    }
    if (e.key === "0") fit();
    if (e.key === "g") grid = !grid;
    if (e.key === "h") pick("Mover");
    if (e.key === "v") pick("Seleccionar");
  }
</script>

<svelte:window
  onkeydown={key}
  onclick={(e) => {
    if (!(e.target as Element).closest("nav")) menu = "";
  }}
/>
<div
  class={["shell", { dark }]}
  style:--accent={auto && accent ? accent : dark ? "#67adff" : "#1967df"}
>
  <header>
    <strong class="flex items-center gap-1 mr-4 text-lg">
      <Zap fill="currentColor" color="var(--accent)" size={23} />CircuitCraft
    </strong>
    {#each Object.entries(menus) as [name, items]}
      <nav>
        <button
          class={[{ active: menu === name }]}
          onclick={() => (menu = menu === name ? "" : name)}
        >
          {name}
        </button>
        {#if menu === name}<div class="popup">
            {#each items as item}<button onclick={() => run(item)}>
                {item}
              </button>{/each}
          </div>{/if}
      </nav>
    {/each}
    <span class="grow"></span>
    <button
      title="Cambiar tema"
      onclick={() => (theme = dark ? "Claro" : "Oscuro")}
    >
      {#if dark}<Sun />{:else}<Moon />{/if}
    </button>
    <button title="Preferencias" onclick={() => show("Preferencias")}>
      <Settings />
    </button>
  </header>
  <section class="tools">
    <button disabled title="Deshacer"><Undo2 /></button><button
      disabled
      title="Rehacer"
    >
      <Redo2 />
    </button><i></i>
    {#each [["Seleccionar", MousePointer2], ["Mover", Hand], ["Cable", Slash], ["Texto", Type]] as pair}
      {const Icon = $derived(pair[1] as typeof Hand)}
      <button
        title={String(pair[0])}
        class={[{ active: tool === pair[0] }]}
        onclick={() => pick(String(pair[0]))}
      >
        <Icon />
      </button>
    {/each}
    <button disabled title="Girar"><RotateCw /></button><i></i>
    <button
      class={[{ active: grid }]}
      title="Rejilla"
      onclick={() => (grid = !grid)}
    >
      <Grid3X3 />
    </button>
    <span class="grow"></span>
    <small>Vista previa</small><i></i><span
      class={["dot", { off: mode !== "En simulación" }]}
    ></span>{mode}
    <button
      disabled={!example}
      title={mode === "En simulación" ? "Pausar" : "Iniciar"}
      onclick={() => run(mode === "En simulación" ? "Pausar" : "Iniciar")}
    >
      {#if mode === "En simulación"}<Pause />{:else}<Play />{/if}
    </button>
    <button title="Detener" disabled={!example} onclick={() => run("Detener")}>
      <Square size={15} color="#e45c60" fill="#e45c60" />
    </button>
  </section>
  <main>
    {#if left}<aside><Library {pick} /></aside>{/if}
    <article>
      <div class="tabs">
        <button
          class={[{ current: example }]}
          onclick={() => run("Abrir ejemplo")}
        >
          Marcha-paro.cc
        </button>
        {#if !example || project !== "Sin título"}<button
            class={[{ current: !example }]}
            onclick={() => {
              example = false;
              mode = "Edición";
              fit();
            }}
          >
            {project}.cc
          </button>{/if}
        <button title="Nuevo proyecto" onclick={() => show("Nuevo proyecto")}>
          <Plus />
        </button>
      </div>
      <div
        class={["paper", { gridlines: grid, pan: tool === "Mover" }]}
        style:background-size={(16 * zoom) / 100 +
          "px " +
          (16 * zoom) / 100 +
          "px"}
        style:background-position={dx + "px " + dy + "px"}
        onwheel={(e) => changeZoom(e.deltaY > 0 ? -10 : 10)}
        role="region" aria-label="Lienzo" onpointerdown={(e) => {
          if (tool === "Mover") e.currentTarget.setPointerCapture(e.pointerId);
        }}
        onpointermove={(e) => {
          if (e.buttons === 1 && tool === "Mover") {
            dx += e.movementX;
            dy += e.movementY;
          }
        }}
      >
        {#if example}<div
            class="sheet"
            style:transform={"translate(" + dx + "px," + dy + "px)"}
          >
            <Diagram
              bind:selected
              {zoom}
              {ref}
              {label}
              running={mode !== "Edición"}
            />
          </div>{/if}
      </div>
    </article>
    {#if right}<aside class="inspector">
        <h2>Propiedades</h2>
        {#if example}
          {const coil = $derived(["Bobina", "KM1", "13–14"].includes(selected))}
          <section>
            <h3>
              <span class="symbol">{coil ? "─▭─" : "⌖"}</span>{names[selected]}
            </h3>
            <label>
              Referencia {#if coil}<input
                  maxlength="7"
                  bind:value={ref}
                />{:else}<input readonly value={selected} />{/if}
            </label>
            {#if coil}<label>
                Tensión<select bind:value={voltage}>
                  <option>230 V CA</option><option>24 V CC</option><option>
                    400 V CA
                  </option>
                </select>
              </label>
              <label>
                <input type="checkbox" bind:checked={label} />Mostrar etiqueta
              </label>{/if}
          </section>
          <section>
            <h3>Estado de ejemplo</h3>
            <div class="flex gap-2 items-center">
              <span
                class={[
                  "dot",
                  { off: mode === "Edición" || selected === "S1" },
                ]}
              ></span>{mode === "Edición"
                ? "Sin simular"
                : selected === "S1"
                  ? "Abierto"
                  : selected === "Bobina"
                    ? "Activada"
                    : "Activo"}
            </div>
          </section>
          {#if coil}<section>
              <h3>Elementos asociados</h3>
              {#each [["13–14", "Contacto NA"], ["KM1", "Potencia"], ["Bobina", "Bobina"]] as [id, name]}
                <button
                  class={["row", { active: selected === id }]}
                  onclick={() => {
                    selected = id;
                    fit();
                  }}
                >
                  {id === "13–14" ? id : ref}
                  <span class="grow">{name}</span><LocateFixed />
                </button>
              {/each}
            </section>{/if}
        {:else}<section>
            <h3>{project}</h3>
            Hoja vacía
          </section>{/if}
      </aside>{/if}
  </main>
  <footer>
    <button title="Componentes" onclick={() => (left = !left)}>
      <PanelLeft />
    </button><button onclick={() => show("Diagnóstico")}>
      <Activity />Diagnóstico
    </button><i></i>Hoja 1<span class="grow truncate">{notice}</span>
    <button title="Propiedades" onclick={() => (right = !right)}>
      <PanelRight />
    </button><i></i>
    <button title="Reducir" onclick={() => changeZoom(-10)}>
      <Minus />
    </button>{zoom}%
    <button title="Ampliar" onclick={() => changeZoom(10)}>
      <Plus />
    </button><button title="Ajustar vista" onclick={fit}><Maximize /></button>
  </footer>
  <dialog bind:this={dialog}>
    <h2>
      {modal}<button title="Cerrar" onclick={() => dialog.close()}>
        <X />
      </button>
    </h2>
    <section>
      {#if modal === "Preferencias"}
        <h3>Apariencia</h3>
        <label>
          Tema<select bind:value={theme}>
            <option>Sistema</option><option>Claro</option><option>
              Oscuro
            </option>
          </select>
        </label>
        <label>
          <input type="checkbox" bind:checked={auto} />Usar el color de acento
          de Windows
        </label>
        <p class="flex items-center gap-2">
          <span class="dot" style:background="var(--accent)"></span>{auto &&
          accent
            ? "Windows · " + accent
            : auto
              ? "Acento no disponible. Se usa el azul de CircuitCraft."
              : "Azul de CircuitCraft"}
        </p>
      {:else if modal === "Nuevo proyecto"}
        <form
          onsubmit={(e) => {
            e.preventDefault();
            project = draft.trim();
            draft = "";
            example = false;
            mode = "Edición";
            fit();
            dialog.close();
          }}
        >
          <label>
            Nombre<input
              required
              maxlength="28"
              bind:value={draft}
              placeholder="Mi circuito"
            />
          </label>
          <p>Hoja temporal. Al cerrar la aplicación se perderá.</p>
          <button class="active mt-4" disabled={!draft.trim()}>
            Crear hoja
          </button>
        </form>
      {:else if modal === "Diagnóstico"}<h3>Sin análisis</h3>
        La validación eléctrica todavía no está disponible. Los estados del
        ejemplo son ilustrativos.
      {:else if modal === "Exportar"}<h3>Formatos previstos</h3>
        PDF · SVG · PNG
        <p>La exportación estará disponible en una próxima versión.</p>
      {:else if modal === "Atajos de teclado"}{#each ["V · Seleccionar", "H · Mover lienzo", "G · Alternar rejilla", "0 · Ajustar vista", "Esc · Cancelar herramienta"] as line}<p>
            {line}
          </p>{/each}
      {:else}<h3>CircuitCraft</h3>
        Prototipo de interfaz para el diseño y la simulación de automatismos
        eléctricos. Sin motor de cálculo.
      {/if}
    </section>
  </dialog>
</div>
