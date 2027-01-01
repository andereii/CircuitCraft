<script lang="ts">
  import { language, t } from "./i18n";
  import { onMount } from "svelte";
  import {
    Zap,
    MousePointer2,
    Hand,
    Slash,
    StepForward,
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
  import Canvas from "./editor/Canvas.svelte";
  import Inspector from "./editor/Inspector.svelte";
  import { Workspace } from "./editor/workspace.svelte";
  import { item } from "./editor/model";
  import Library from "./Library.svelte";
  let theme = $state(localStorage.theme || "Sistema"),
    auto = $state(localStorage.auto === "true"),
    accent = $state(""),
    system = $state(matchMedia("(prefers-color-scheme:dark)").matches);
  let dark = $derived(theme === "Sistema" ? system : theme === "Oscuro");
  $effect(() => {
    document.documentElement.lang = $language;
    localStorage.setItem("language", $language);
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

  const w = new Workspace();
  let left = $state(true),
    right = $state(true),
    menu = $state(""),
    modal = $state(""),
    draft = $state("");
  let dialog: HTMLDialogElement;
  const en = $derived($language === "en");
  const status = $derived(
    w.failure
      ? ((
          {
            condition: en ? "Invalid condition" : "Condición no válida",
            audio: en ? "Audio unavailable" : "Sonido no disponible",
            frame: en
              ? "Invalid simulation data"
              : "Datos de simulación no válidos",
            number: en
              ? "Enter a whole number to continue"
              : "Introduce un número entero para continuar",
            short: en ? "Short circuit" : "Cortocircuito",
            unstable: en ? "Unstable circuit" : "Circuito inestable",
            pins: en
              ? "Three consecutive pins required"
              : "Se necesitan tres bornes consecutivos",
            engine: en ? "Engine unavailable" : "Motor no disponible",
          } as Record<string, string>
        )[w.failure] ?? w.failure)
      : w.start
        ? en
          ? "Choose destination"
          : "Selecciona el destino"
        : (w.hint?.[$language] ??
          (w.tool === "wire" ? item(w.cable)[$language] : "")),
  );
  const mode = $derived(
    w.running ? "En simulación" : w.state.Time ? "En pausa" : "Edición",
  );
  onMount(() => {
    void w.load();
    const timer = setInterval(() => {
      if (w.running) w.tick();
    }, 50);
    return () => {
      clearInterval(timer);
      w.audio.close();
    };
  });
  const menus: Record<string, string[]> = {
    Archivo: ["Nuevo proyecto", "Abrir ejemplo", "Exportar"],
    Editar: ["Deshacer", "Rehacer", "Preferencias"],
    Ver: [
      "Componentes",
      "Propiedades",
      "Rejilla",
      "Ajustar vista",
      "Diagnóstico",
    ],
    Insertar: ["Biblioteca", "Cable"],
    Simulación: ["Iniciar", "Pausar", "Detener"],
    Ayuda: ["Atajos de teclado", "Acerca de CircuitCraft"],
  };
  function show(title: string) {
    menu = "";
    modal = title;
    dialog.showModal();
  }

  function run(action: string) {
    menu = "";
    switch (action) {
      case "Abrir ejemplo":
        w.open(0);
        break;
      case "Componentes":
        left = !left;
        break;
      case "Propiedades":
        right = !right;
        break;
      case "Biblioteca":
        left = true;
        break;
      case "Rejilla":
        w.grid = !w.grid;
        break;
      case "Ajustar vista":
        w.fit();
        break;
      case "Cable":
        w.pick(1905);
        break;
      case "Iniciar":
        if (!w.running) w.toggle();
        break;
      case "Pausar":
        w.running = false;
        break;
      case "Detener":
        w.stop();
        break;
      case "Deshacer":
        w.history(true);
        break;
      case "Rehacer":
        w.history(false);
        break;
      default:
        show(action);
    }
  }
  function changeZoom(n: number) {
    w.zoom = Math.min(300, Math.max(30, w.zoom + n));
  }
  let pendingZoom = 0;
  /** A mouse notch zooms 10 %. A trackpad sends many small deltas to add up. */
  function wheel(e: WheelEvent) {
    e.preventDefault();
    const pixels = e.deltaMode ? e.deltaY * 33 : e.deltaY;
    // Chromium reports a pinch as Ctrl plus the wheel, with smaller deltas.
    const percent = e.ctrlKey ? pixels : pixels / 10;
    pendingZoom -= Math.max(-10, Math.min(10, percent));
    const whole = Math.trunc(pendingZoom);
    pendingZoom -= whole;
    if (whole) changeZoom(whole);
  }
  function key(e: KeyboardEvent) {
    if (
      dialog.open ||
      e.target instanceof HTMLInputElement ||
      e.target instanceof HTMLSelectElement
    )
      return;
    if (e.ctrlKey && ["z", "y"].includes(e.key)) {
      e.preventDefault();
      w.history(e.key === "z");
      return;
    }
    if (e.key === "Escape") {
      menu = "";
      w.cancel();
    }
    if (e.key === "Delete") w.remove();
    if (e.key === "0") w.fit();
    if (e.key === "g") w.grid = !w.grid;
    if (e.key === "h") {
      w.cancel();
      w.tool = "pan";
    }
    if (e.key === "v") w.cancel();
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
          {$t(name)}
        </button>
        {#if menu === name}<div class="popup">
            {#each items as item}<button onclick={() => run(item)}>
                {$t(item)}
              </button>{/each}
          </div>{/if}
      </nav>
    {/each}
    <span class="grow"></span>
    <button
      title={$t("Cambiar tema")}
      onclick={() => (theme = dark ? "Claro" : "Oscuro")}
    >
      {#if dark}<Sun />{:else}<Moon />{/if}
    </button>
    <button title={$t("Preferencias")} onclick={() => show("Preferencias")}>
      <Settings />
    </button>
  </header>

  <section class="tools">
    <button
      title={$t("Deshacer")}
      disabled={!w.undo.length}
      onclick={() => w.history(true)}
    >
      <Undo2 />
    </button>
    <button
      title={$t("Rehacer")}
      disabled={!w.redo.length}
      onclick={() => w.history(false)}
    >
      <Redo2 />
    </button><i></i>
    <button
      title={$t("Seleccionar")}
      class={{ active: w.tool === "select" }}
      onclick={() => w.cancel()}
    >
      <MousePointer2 />
    </button>
    <button
      title={$t("Mover")}
      class={{ active: w.tool === "pan" }}
      onclick={() => {
        w.cancel();
        w.tool = "pan";
      }}
    >
      <Hand />
    </button>
    <button
      title={$t("Cable")}
      class={{ active: w.tool === "wire" }}
      onclick={() => w.pick(1905)}
    >
      <Slash />
    </button>
    <button
      title={$t("Girar")}
      disabled={!w.part}
      onclick={() => {
        if (w.part) {
          w.save();
          w.part.angle = (w.part.angle + 90) % 360;
        }
      }}
    >
      <RotateCw />
    </button><i></i>
    <button
      title={$t("Rejilla")}
      class={{ active: w.grid }}
      onclick={() => (w.grid = !w.grid)}
    >
      <Grid3X3 />
    </button>
    <span class="grow"></span><small>
      {(w.state.Time / 1000).toFixed(2)} s
    </small><i></i>
    <span class={["dot", { off: !w.running }]}></span>{$t(mode)}
    <button
      disabled={!w.ready}
      title={$t(w.running ? "Pausar" : "Iniciar")}
      onclick={() => w.toggle()}
    >
      {#if w.running}<Pause />{:else}<Play />{/if}
    </button>
    <button
      disabled={!w.ready || w.running}
      title={en ? "Step 50 ms" : "Paso de 50 ms"}
      onclick={() => w.tick()}
    >
      <StepForward />
    </button>
    <button title={$t("Detener")} onclick={() => w.stop()}>
      <Square color="#e45c60" fill="#e45c60" />
    </button>
  </section>
  <main>
    {#if left}<aside><Library {w} /></aside>{/if}
    <article>
      <div class="tabs">
        {#each w.sheets as sheet, i}<button
            class={{ current: w.index === i }}
            onclick={() => w.open(i)}
          >
            {i === 0 ? $t(sheet.title) : sheet.title}
          </button>{/each}
        <button
          title={$t("Nuevo proyecto")}
          onclick={() => show("Nuevo proyecto")}
        >
          <Plus />
        </button>
      </div>
      <div
        class={["paper", { gridlines: w.grid }]}
        style:background-size={(12 * w.zoom) / 100 +
          "px " +
          (12 * w.zoom) / 100 +
          "px"}
        style:background-position={w.dx + "px " + w.dy + "px"}
        onwheel={wheel}
      >
        <div
          class="sheet"
          style:transform={"translate(" + w.dx + "px," + w.dy + "px)"}
        >
          <Canvas {w} />
        </div>
      </div>
    </article>
    {#if right}<aside class="inspector"><Inspector {w} /></aside>{/if}
  </main>
  <footer>
    <button title={$t("Componentes")} onclick={() => (left = !left)}>
      <PanelLeft />
    </button><button onclick={() => show("Diagnóstico")}>
      <Activity />{$t("Diagnóstico")}
    </button><i></i>{w.sheet.parts.length} · {$t("Componentes")}<span
      class="grow truncate"
    >
      {status}
    </span>
    <button title={$t("Propiedades")} onclick={() => (right = !right)}>
      <PanelRight />
    </button><i></i>
    <button title={$t("Reducir")} onclick={() => changeZoom(-10)}>
      <Minus />
    </button>{w.zoom}%
    <button title={$t("Ampliar")} onclick={() => changeZoom(10)}>
      <Plus />
    </button><button title={$t("Ajustar vista")} onclick={() => w.fit()}>
      <Maximize />
    </button>
  </footer>
  <dialog bind:this={dialog}>
    <h2>
      {$t(modal)}<button title={$t("Cerrar")} onclick={() => dialog.close()}>
        <X />
      </button>
    </h2>
    <section>
      {#if modal === "Preferencias"}
        <h3>{$t("Apariencia")}</h3>
        <label>
          <input
            type="checkbox"
            checked={w.sound}
            onchange={() => w.toggleSound()}
          />{en ? "Audible indicators" : "Señales acústicas"}
        </label>
        <label>
          {$t("Idioma")}<select bind:value={$language}>
            <option value="es" lang="es">Español</option><option
              value="en"
              lang="en"
            >
              English
            </option>
          </select>
        </label>
        <label>
          {$t("Tema")}<select bind:value={theme}>
            <option value="Sistema">{$t("Sistema")}</option><option
              value="Claro"
            >
              {$t("Claro")}
            </option><option value="Oscuro">{$t("Oscuro")}</option>
          </select>
        </label>
        <label>
          <input type="checkbox" bind:checked={auto} />{$t(
            "Usar el color de acento de Windows",
          )}
        </label>
        <p class="flex items-center gap-2">
          <span class="dot" style:background="var(--accent)"></span>{auto &&
          accent
            ? "Windows · " + accent
            : auto
              ? $t("Acento no disponible. Se usa el azul de CircuitCraft.")
              : $t("Azul de CircuitCraft")}
        </p>
      {:else if modal === "Nuevo proyecto"}
        <form
          onsubmit={(e) => {
            e.preventDefault();
            w.create(draft.trim());
            draft = "";
            dialog.close();
          }}
        >
          <label>
            {$t("Nombre")}<input
              required
              maxlength="28"
              bind:value={draft}
              placeholder={$t("Mi circuito")}
            />
          </label>
          <p>{$t("Hoja temporal. Al cerrar la aplicación se perderá.")}</p>
          <button class="active mt-4" disabled={!draft.trim()}>
            {$t("Crear hoja")}
          </button>
        </form>
      {:else if modal === "Diagnóstico"}<h3>
          {w.failure
            ? status
            : en
              ? "Virtual simulation"
              : "Simulación virtual"}
        </h3>
        <p>
          {w.sheet.parts.length} · {$t("Componentes")} · {w.sheet.wires.length} ×
          {$t("Cable")}
        </p>
        <p>
          {en
            ? "Discrete teaching model. No real equipment or current calculation."
            : "Modelo didáctico discreto. Sin equipos reales ni cálculo de intensidad."}
        </p>{:else if modal === "Exportar"}<h3>{$t("Formatos previstos")}</h3>
        PDF · SVG · PNG
        <p>{$t("La exportación estará disponible en una próxima versión.")}</p>
      {:else if modal === "Atajos de teclado"}{#each ["V · Seleccionar", "H · Mover lienzo", "G · Alternar rejilla", "0 · Ajustar vista", "Esc · Cancelar herramienta"] as line}<p>
            {$t(line)}
          </p>{/each}
      {:else}<h3>CircuitCraft</h3>
        {en
          ? "Local simulation of electrical control circuits."
          : "Simulación local de automatismos eléctricos."}
      {/if}
    </section>
  </dialog>
</div>
