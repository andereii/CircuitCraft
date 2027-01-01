<script lang="ts">
  import { t, language } from "../i18n";
  import { isProtection, item } from "./model";
  import type { Workspace } from "./workspace.svelte";
  import { Trash2, RotateCw, LocateFixed } from "@lucide/svelte";
  let { w }: { w: Workspace } = $props();
  const p = $derived(w.part);
  const en = $derived($language === "en");
  const say = (es: string, eng: string) => (en ? eng : es);
  const memory = $derived(p ? w.state.States[p.ID] : undefined);
  const address = (base: string, n: number) =>
    base + Math.floor(n / 8) + "." + (n % 8);
  let bank = $state(0);
</script>

<h2>{$t("Propiedades")}</h2>
{#if w.wire >= 0 && w.sheet.wires[w.wire]}
  {const line = $derived(w.sheet.wires[w.wire])}
  <section>
    <h3>{$t("Cable")}</h3>
    <label>
      {say("Grosor", "Width")}<input
        type="range"
        min="1"
        max="4"
        bind:value={line.width}
      />
    </label>
    <label>
      Color<input
        type="color"
        value={line.color || "#236acf"}
        oninput={(e) => (line.color = e.currentTarget.value)}
      />
    </label>
    <label>
      <input type="checkbox" bind:checked={line.horizontal} />{say(
        "Giro horizontal",
        "Horizontal bend",
      )}
    </label>
    <button onclick={() => w.remove()}>
      <Trash2 />{say("Eliminar", "Remove")}
    </button>
  </section>
{:else if p}
  {const c = $derived(p.Code)}
  {const def = $derived(item(c))}
  {const g = $derived(def.group)}
  <section>
    <h3>{def[$language]} <small>{g}.{def.index}</small></h3>
    <label>
      {$t("Referencia")}<input
        maxlength="20"
        list="references"
        onfocus={() => w.save()}
        bind:value={p.Ref}
      />
    </label>
    <datalist id="references">
      {#each w.sheet.parts as other}<option value={other.Ref}></option>{/each}
    </datalist>
    <label>
      {say("Función", "Caption")}<input bind:value={p.caption} maxlength="32" />
    </label>
    <label>
      <input type="checkbox" bind:checked={p.show} />{$t("Mostrar etiqueta")}
    </label>
    {#if [2, 3, 4, 6, 7, 8, 9, 11, 13, 14, 16, 17, 18].includes(g) || c === 1220}
      <label>
        {c === 410
          ? say("Segundo KM", "Second KM")
          : say("Señal", "Signal")}<input
          list="references"
          maxlength="180"
          placeholder={c === 1403 ? "I0.0 * _I0.1" : "I0.0"}
          bind:value={p.Link}
        />
      </label>
    {/if}
    {#if c === 1012 || c === 1013}
      <small>{say("Piloto de señalización", "Indicator lamp")} · X1 / X2</small>
    {/if}
    {#if g === 7 || (c >= 401 && c <= 405) || g === 13}
      <small>
        {say(
          "Usa la misma referencia que la bobina o variable.",
          "Match the coil or variable reference.",
        )}
      </small>
    {/if}
    {#if [1201, 1202, 1204, 1205, 1206].includes(c)}
      <label>
        {say("Entradas", "Inputs")}<select
          value={p.labels.length - 1}
          onchange={(e) => {
            if (p)
              w.resize(p, [
                ..."ABCDE".slice(0, Number(e.currentTarget.value)),
                "Q",
              ]);
          }}
        >
          {#each [2, 3, 4, 5] as count}<option value={count}>
              {count}
            </option>{/each}
        </select>
      </label>
    {/if}
    {#if g === 9 && ![907, 908].includes(c)}
      <label>
        {say("Salida", "Output")}<select
          value={p.Mode}
          onchange={(e) => {
            if (!p) return;
            const v = e.currentTarget.value;
            w.resize(p, v ? ["+", "-", "Q"] : ["1", "2"]);
            p.Mode = v;
          }}
        >
          <option value="">{say("2 hilos", "2 wires")}</option><option>
            PNP
          </option><option>NPN</option>
        </select>
      </label>
    {/if}
    {#if c === 1403 || c === 1406}<small>
        {say("Condición", "Condition")} · * AND · + OR · _ NOT · FP(I0.0) · FN(I0.1)
      </small>{/if}
    {#if c === 616 || c === 617}
      <label>
        {say("Excitación", "Drive mode")}<select bind:value={p.Mode}>
          <option value="">{say("Simple", "Wave")}</option>
          <option value="dual">{say("Doble", "Dual")}</option>
          <option value="half">{say("Medio paso", "Half step")}</option>
        </select>
      </label>
    {/if}
    {#if c === 1414}<small>
        {say("Activa la subsecuencia con", "Start the subsequence with")}
        {p.Ref}.start · {say("Señal = fin", "Signal = done")}
      </small>{/if}
    {#if c === 1404}
      <label>
        {say("Acción", "Action")}<select bind:value={p.Mode}>
          <option value="">N</option>{#each ["D", "L", "S", "R"] as v}<option>
              {v}
            </option>{/each}
        </select>
      </label>
    {/if}
    {#if g === 2 || g === 3}
      <label>
        {[306, 307].includes(c)
          ? say("Fuga (mA)", "Leakage (mA)")
          : c >= 314
            ? say("Pico (V)", "Surge (V)")
            : say("Carga (A)", "Load (A)")}<input
          type="number"
          min="0"
          bind:value={p.Value}
        />
      </label>
      <label>
        {say("Límite", "Limit")}<input
          type="number"
          min="1"
          bind:value={p.Limit}
        />
      </label>
      <small>
        {say(
          "Magnitud virtual introducida manualmente.",
          "Manually injected virtual value.",
        )}
      </small>
    {/if}
    {#if [713, 714, 715, 716, 1007, 1009, 1213, 1315].includes(c)}
      <label>OFF (ms)<input type="number" min="0" bind:value={p.Off} /></label>
    {/if}
    {#if [1011, 1214, 1215, 1316, 1317].includes(c)}
      <label>OFF<input type="number" min="0" bind:value={p.Off} /></label>
    {/if}
    {#if c === 605 || [607, 608, 610, 611, 612, 613].includes(c)}
      {#if c !== 605}
        <label>
          {say("Control", "Control")}<select bind:value={p.Mode}>
            <option value="">{say("Directo", "Direct")}</option><option
              value="reverse"
            >
              {say("Inverso", "Reverse")}
            </option><option value="ramp">{say("Rampa", "Ramp")}</option>
          </select>
        </label>
      {/if}
      {#if p.Mode === "ramp" || c === 605}<label>
          {say("Rampa (ms)", "Ramp (ms)")}<input
            type="number"
            min="0"
            max="20000"
            bind:value={p.Delay}
          />
        </label>{/if}
    {/if}
    {#if c >= 607 && c <= 614}
      <label>
        {c <= 609 ? "Hz" : "V"}<input
          type="number"
          min="0"
          max={c <= 609 ? 400 : 600}
          bind:value={p.Value}
        />
      </label>
      <input
        aria-label={en ? "Setpoint" : "Consigna"}
        type="range"
        min="0"
        max={c <= 609 ? 400 : 600}
        bind:value={p.Value}
      />
    {/if}
    {#if c === 1010}
      <label>
        {say("Inicio (min)", "Start (min)")}<input
          type="number"
          min="0"
          max="1439"
          bind:value={p.Delay}
        />
      </label>
      <label>
        {say("Fin (min)", "End (min)")}<input
          type="number"
          min="0"
          max="1440"
          bind:value={p.Limit}
        />
      </label>
      <label>
        {say("Reloj (min)", "Clock (min)")}<input
          type="number"
          min="0"
          max="10079"
          bind:value={p.Value}
        />
      </label>
      <div class="bits">
        {#each (en ? "MTWTFSS" : "LMXJVSD").split("") as day, i}<button
            class={{ active: p.Days & (1 << i) }}
            onclick={() => {
              if (p) p.Days ^= 1 << i;
            }}
          >
            {day}
          </button>{/each}
      </div>
    {:else if (c >= 705 && c <= 716) || (c >= 1005 && c <= 1009) || [1013, 1209, 1210, 1211, 1212, 1213, 1311, 1312, 1313, 1314, 1315, 1404, 1711, 1712, 1714, 1811, 1812, 1814].includes(c)}
      <label>
        {say("Tiempo (ms)", "Time (ms)")}<input
          type="number"
          min="1"
          max="3600000"
          bind:value={p.Delay}
        />
      </label>
    {/if}
    {#if (c >= 911 && c <= 916) || [1109, 1110, 1225].includes(c)}
      <label>
        {say("Valor", "Value")}<input
          type="number"
          min="0"
          max={c === 1225 ? 15 : 10000}
          bind:value={p.Value}
        />
      </label>
    {/if}
    {#if (c >= 911 && c <= 916) || [1011, 1109, 1110, 1214, 1215, 1316, 1317].includes(c)}
      <label>
        {say("Umbral", "Threshold")}<input
          type="number"
          min="1"
          bind:value={p.Limit}
        />
      </label>
    {/if}
    {#if [1216, 1217, 1218].includes(c)}
      <label>
        {say("Formato", "Format")}<select bind:value={p.Mode}>
          <option value="">BIN</option><option>BCD</option>
        </select>
      </label>
    {/if}
    {#if g === 16 || c === 514}
      <label>
        {say("Avance %", "Extend %")}<input
          type="number"
          min="1"
          max="100"
          bind:value={p.Value}
        />
      </label>
      <label>
        {say("Retorno %", "Return %")}<input
          type="number"
          min="1"
          max="100"
          bind:value={p.Limit}
        />
      </label>
      {#if g === 16}
        <label>
          {say("Válvula", "Valve")}<select bind:value={p.Mode}>
            <option value="spring">{say("Muelle", "Spring")}</option><option
              value="hold"
            >
              {say("Bloqueo", "Hold")}
            </option><option value="memory">
              {say("Biestable", "Bistable")}
            </option>
          </select>
        </label>
        <small>{p.Ref}+ / {p.Ref}− · {p.Ref}.0 / {p.Ref}.1</small>
      {/if}
      <progress value={memory?.Position || 0} max="1000"></progress>
    {/if}
    {#if g === 15 && ![1512, 1513, 1515, 1516].includes(c)}
      <label>
        {say("Banco", "Bank")}<input
          type="number"
          min="0"
          max="127"
          bind:value={p.Bank}
        />
      </label>
      {#if c === 1501 || c === 1502}
        {#each p.labels as pin, i}
          <label>
            {pin}<input
              maxlength="12"
              placeholder={address(c === 1501 ? "I" : "Q", p.Bank * 8 + i)}
              bind:value={p.Channels[i]}
            />
          </label>
        {/each}
      {/if}
      {#if c === 1517}
        <div class="bits">
          {#each p.labels as pin, i}<button
              onclick={() => {
                if (p) p.Mask ^= 1 << i;
              }}
            >
              {pin}
              {p.Mask & (1 << i) ? "Q" : "I"}
            </button>{/each}
        </div>
      {/if}
    {/if}
    {#if c === 1719 || c === 1819}
      <div class="bits">
        {#each [1, 2, 3, 4] as n, i}<button
            class={{ active: p.Value & (1 << i) }}
            onclick={() => {
              if (p) p.Value ^= 1 << i;
            }}
          >
            S{n}
          </button>{/each}
      </div>
    {/if}
    {#if [801, 1012, 1013, 1221, 1223, 1224, 1717, 1817, 1718, 1818].includes(c)}<label>
        Color<input type="color" bind:value={p.color} />
      </label>{/if}
    {#if g === 17 || g === 18}
      <label>
        {say("Vista", "View")}<select
          value={g}
          onchange={(e) => {
            if (p) p.Code = Number(e.currentTarget.value) * 100 + def.index;
          }}
        >
          <option value={17}>2D</option><option value={18}>3D</option>
        </select>
      </label>
    {/if}
    <label>
      {say("Tamaño", "Size")}<select bind:value={p.scale}>
        {#each [0.75, 1, 1.25, 1.5] as num}<option value={num}>
            {num * 100}%
          </option>{/each}
      </select>
    </label>
    <div class="flex gap-2">
      <button
        title={$t("Girar")}
        onclick={() => {
          w.save();
          if (p) p.angle = (p.angle + 90) % 360;
        }}
      >
        <RotateCw />
      </button>
      <button onclick={() => w.remove()}>
        <Trash2 />{say("Eliminar", "Remove")}
      </button>
    </div>
  </section>
  <section>
    <h3>
      {say("Estado", "State")} · {memory?.Fault
        ? say("Disparo", "Tripped")
        : memory && isProtection(c)
          ? say("Cerrado", "Closed")
          : memory?.Active
            ? "ON"
            : "OFF"}
    </h3>
    {#if memory?.Rate}<p>
        {memory.Rate}
        {g === 16 ? "%" : c <= 508 || (c >= 607 && c <= 609) ? "Hz" : "V"}
      </p>{/if}{#if memory}<small>
        {memory.Count ? memory.Count + " · " : ""}{(
          w.state.Time / 1000
        ).toFixed(2)} s
      </small>{/if}
    {#if [2, 3, 4, 7, 8, 9, 16].includes(g) || [604, 605, 606, 607, 608, 609, 614, 610, 611, 612, 613, 1109, 1110, 1220, 1225, 1301, 1302, 1303, 1304, 1403, 1406, 1512, 1513].includes(c) || g === 17 || g === 18}
      <button
        class={{ active: p.On }}
        onclick={() => {
          if (p) w.operate(p);
        }}
      >
        {#if w.needsRearm(p)}
          {g === 2
            ? say("Sustituir fusible", "Replace fuse")
            : say("Rearmar", "Rearm")}
        {:else}
          {isProtection(c) || g === 3
            ? say("Alternar fallo", "Toggle fault")
            : say("Accionar", "Operate")} · {p.On ? "1" : "0"}
        {/if}
      </button>
      {#if w.needsRearm(p) && p.Limit > 0 && p.Value >= p.Limit}<small>
          {say(
            "El valor introducido alcanza el límite. Redúcelo para volver a cerrar.",
            "The entered value reaches the limit. Lower it to close again.",
          )}
        </small>{/if}
    {/if}
    {#each w.sheet.parts.filter((other) => other.ID !== p?.ID && other.Ref === p?.Ref) as other}
      <button class="row" onclick={() => (w.selected = other.ID)}>
        <LocateFixed />{item(other.Code)[$language]}
      </button>
    {/each}
  </section>
  {#if p.labels.length}
    <details>
      <summary>{say("Bornes", "Terminals")} · {p.labels.length}</summary>
      {#each p.labels as pin, i}
        <label>
          <button
            onclick={() => {
              if (p) w.connect([p.ID, i]);
            }}
          >
            {i + 1} · {w.state.Signals[p.ID]?.[i] ?? "–"}
          </button><input
            aria-label={"Pin " + (i + 1)}
            maxlength="6"
            bind:value={p.labels[i]}
          />
        </label>
      {/each}
    </details>
  {/if}
{:else}
  <section>
    <h3>{w.sheet.title}</h3>
    <p>
      {say(
        "Selecciona un componente y pulsa en el lienzo. Une dos bornes con dos clics o arrastrando.",
        "Choose a component and click the canvas. Connect terminals with two clicks or by dragging.",
      )}
    </p>
  </section>
{/if}
{#if w.tool === "wire"}<section>
    <h3>{item(w.cable)[$language]}</h3>
    <label>
      {say("Grosor", "Width")}<input
        type="range"
        min="1"
        max="4"
        bind:value={w.thickness}
      />
    </label><input type="color" bind:value={w.color} />
  </section>{/if}
<details open={p && item(p.Code).group === 15}>
  <summary>{say("E/S virtual", "Virtual I/O")}</summary>
  <label>
    {say("Banco", "Bank")}<input
      type="number"
      min="0"
      max="127"
      bind:value={bank}
    />
  </label>
  <div class="bits">
    {#each Array(8) as _, i}
      {const k = $derived(address("I", bank * 8 + i))}
      <button
        class={{ active: w.inputs[k] }}
        onclick={() => (w.inputs[k] = !w.inputs[k])}
      >
        {k}
      </button>
    {/each}
  </div>
  <div class="bits">
    {#each Array(8) as _, i}
      {const q = $derived(address("Q", bank * 8 + i))}
      <span>{q} · {w.state.Outputs[q] ? 1 : 0}</span>
    {/each}
  </div>
</details>

<style>
  section {
    overflow-wrap: anywhere;
  }
  summary {
    font-weight: 600;
    cursor: pointer;
  }
  details {
    padding: 14px;
    border-bottom: 1px solid var(--line);
  }
  .bits {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 10px;
    font-size: 12px;
  }
  .bits button {
    padding: 5px;
    background: var(--field);
  }
  .bits button.active {
    background: var(--tint);
  }
  button.row {
    white-space: normal;
    text-align: left;
  }
  progress {
    width: 100%;
    accent-color: var(--accent);
  }
</style>
