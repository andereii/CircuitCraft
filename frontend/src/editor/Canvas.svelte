<script lang="ts">
  import { language, t } from "../i18n";
  import {
    item,
    width,
    offset,
    pinXY,
    type Part,
    type Pin,
    type Wire,
  } from "./model";
  import type { Workspace } from "./workspace.svelte";
  import Glyph from "./Glyph.svelte";
  let { w }: { w: Workspace } = $props();

  let plane: SVGGElement;
  let drag: { p: Part; x: number; y: number } | null = null;
  let cursor = $state({ x: 0, y: 0 });
  let held: Part | undefined;
  let panning = false;
  let moved = false;
  const point = (e: MouseEvent) =>
    new DOMPoint(e.clientX, e.clientY).matrixTransform(
      plane.getScreenCTM()!.inverse(),
    );
  const parts = $derived(new Map(w.sheet.parts.map((p) => [p.ID, p])));
  const loc = (pin: Pin) => offset(parts.get(pin[0])!, pin[1]);
  function route(
    a: { x: number; y: number },
    b: { x: number; y: number },
    horizontal = false,
  ) {
    return (
      "M" +
      a.x +
      " " +
      a.y +
      (horizontal
        ? "H" + (a.x + b.x) / 2 + "V" + b.y + "H" + b.x
        : "V" + (a.y + b.y) / 2 + "H" + b.x + "V" + b.y)
    );
  }
  function move(e: PointerEvent) {
    const v = point(e);
    cursor = { x: v.x, y: v.y };
    if (panning) {
      w.dx += e.movementX;
      w.dy += e.movementY;
    }
    if (!drag) return;
    const { p, x, y } = drag;
    if (!moved && Math.abs(v.x - x - p.x) + Math.abs(v.y - y - p.y) < 5) return;
    if (!moved) w.save();
    moved = true;
    p.x = Math.round((v.x - x) / 12) * 12;
    p.y = Math.round((v.y - y) / 12) * 12;
  }
  function press(e: PointerEvent, p: Part) {
    if (w.tool === "pan" || w.palette || e.button !== 0) return;
    e.stopPropagation();
    w.selected = p.ID;
    w.wire = -1;
    if (w.running) {
      if ([801, 802, 803, 804, 805, 1716, 1816].includes(p.Code)) {
        p.On = true;
        held = p;
        w.tick();
      } else w.operate(p);
    } else {
      const v = point(e);
      drag = { p, x: v.x - p.x, y: v.y - p.y };
      moved = false;
    }
  }
  function release() {
    if (held) {
      held.On = false;
      held = undefined;
    }
    drag = null;
    panning = false;
  }
  function background(e: PointerEvent) {
    if (w.tool === "pan" || e.button === 1) {
      panning = true;
      return;
    }
    const p = point(e);
    if (w.palette) w.place(p.x, p.y);
    else if (w.start && w.tool === "wire") {
      const from = w.start;
      w.palette = 1911;
      w.place(p.x, p.y);
      w.start = from;
      w.tool = "wire";
      w.connect([w.selected, 0]);
      w.start = [w.selected, 0];
    } else {
      w.selected = 0;
      w.wire = -1;
      w.start = null;
    }
  }
  let initial: Pin | null = null;
  function startPin(e: PointerEvent, pin: Pin) {
    e.stopPropagation();
    initial = null;
    if (!w.start) initial = pin;
    w.connect(pin);
  }
  function endPin(pin: Pin) {
    if (initial && String(initial) !== String(pin) && w.start) w.connect(pin);
    initial = null;
  }
  function selectWire(wire: Wire) {
    w.selected = 0;
    w.wire = w.sheet.wires.indexOf(wire);
    w.start = null;
  }
</script>

<svelte:window
  onpointerup={release}
  onpointercancel={release}
  onblur={release}
/>
<svg
  class={["drawing", { placing: w.palette !== 0 || !!w.start }]}
  viewBox="0 0 744 684"
  role="application"
  aria-label={$t("Lienzo")}
  onpointerdown={background}
  oncontextmenu={(e) => {
    e.preventDefault();
    w.cancel();
  }}
  onpointermove={move}
  ondragover={(e) => e.preventDefault()}
  ondrop={(e) => {
    e.preventDefault();
    if (e.dataTransfer?.getData("application/x-circuitcraft") && w.palette) {
      const v = point(e);
      w.place(v.x, v.y);
    }
  }}
>
  <g
    bind:this={plane}
    transform={"translate(" +
      372 +
      " " +
      342 +
      ") scale(" +
      w.zoom / 100 +
      ") translate(-372 -342)"}
  >
    {#if w.index === 0}
      <g
        text-anchor="middle"
        fill="currentColor"
        font-size="14"
        font-weight="600"
        letter-spacing="4"
      >
        <text x="156" y="30">{$t("POTENCIA")}</text><text x="498" y="30">
          {$t("MANDO")}
        </text>
      </g>
    {/if}
    {#each w.sheet.wires as wire, i}
      {const path = $derived(route(loc(wire.A), loc(wire.B), wire.horizontal))}
      {const value = $derived(w.state.Signals[wire.A[0]]?.[wire.A[1]])}
      <path
        d={path}
        fill="none"
        stroke={i === w.wire
          ? "var(--accent)"
          : value === 99
            ? "#e85151"
            : value > 0
              ? "var(--green)"
              : wire.color || "currentColor"}
        stroke-width={wire.width + (i === w.wire ? 2 : 0)}
      />
      <path
        d={path}
        fill="none"
        stroke="transparent"
        stroke-width="10"
        role="button"
        aria-label={$t("Cable") + " " + (i + 1)}
        tabindex="0"
        onkeydown={(e) => {
          if (e.key === "Enter") selectWire(wire);
        }}
        onpointerdown={(e) => {
          if (!w.palette && w.tool !== "pan") {
            e.stopPropagation();
            selectWire(wire);
          }
        }}
      />
    {/each}
    {#if w.start}<path
        d={route(loc(w.start), cursor)}
        stroke="var(--accent)"
        fill="none"
        stroke-width="2"
        stroke-dasharray="5 3"
        pointer-events="none"
      />{/if}
    {#each w.sheet.parts as p (p.ID)}
      {const s = $derived(w.state.States[p.ID])}
      {const size = $derived(width(p))}
      <g
        transform="translate({p.x} {p.y}) rotate({p.angle}) scale({p.scale})"
        style:color={s?.Fault
          ? "#f45259"
          : s?.Active
            ? "var(--green)"
            : "var(--ink)"}
      >
        <g
          role="button"
          tabindex="0"
          aria-label={p.Ref}
          data-part={p.ID}
          onpointerdown={(e) => press(e, p)}
          ondblclick={() => {
            w.selected = p.ID;
            document
              .querySelector<HTMLInputElement>(".inspector input[list]")
              ?.focus();
          }}
          onkeydown={(e) => {
            if (e.key === "Enter") {
              w.selected = p.ID;
              if (w.running) w.operate(p);
            }
          }}
        >
          <title>{item(p.Code)[$language]} · {p.Ref}</title>
          <rect
            x={-size / 2 - 4}
            y="-31"
            width={size + 8}
            height="62"
            fill={w.selected === p.ID ? "var(--tint)" : "transparent"}
            stroke={w.selected === p.ID ? "var(--accent)" : "transparent"}
            rx="3"
          />
          {#each p.labels as _, i}
            {const xy = $derived(pinXY(p, i))}
            <line
              x1={xy.x}
              x2={xy.x}
              y1={xy.y}
              y2={Math.sign(xy.y) * (p.Code >= 101 && p.Code <= 113 ? 3 : 17)}
              stroke="currentColor"
              stroke-width="1.8"
            />
          {/each}
          {#if item(p.Code).group === 5 && p.Code !== 514}
            {#each p.labels as label, i}
              {const xy = $derived(pinXY(p, i))}
              <line
                x1={xy.x}
                y1="-17"
                x2={xy.x * 0.4}
                y2="-8"
                stroke="currentColor"
              />
            {/each}
          {/if}
          <Glyph code={p.Code} state={s} w={size} color={p.color} />
          {#if p.show}<text
              x={size / 2 + 10}
              y="1"
              font-weight="600"
              fill="var(--ink)"
              font-size="15"
            >
              {p.Ref}
            </text>{/if}
          <text x={size / 2 + 10} y="17" font-size="12" fill="var(--ink)">
            {p.caption ||
              (w.index === 0 && p.ID === 7
                ? $t("(Paro)")
                : w.index === 0 && p.ID === 8
                  ? $t("(Marcha)")
                  : "")}
          </text>
          {#if s && (s.Count || s.Direction || s.Fault)}<text
              fill="currentColor"
              x={-size / 2 - 8}
              text-anchor="end"
              y="5"
            >
              {s.Fault
                ? "⚠"
                : s.Direction
                  ? s.Direction > 0
                    ? "↻"
                    : "↺"
                  : s.Count}
            </text>{/if}
        </g>
        {#each p.labels as label, i}
          {const xy = $derived(pinXY(p, i))}
          <g
            role="button"
            tabindex="0"
            aria-label={p.Ref + " · " + label}
            data-pin={p.ID + "-" + i}
            onpointerdown={(e) => startPin(e, [p.ID, i])}
            onpointerup={() => endPin([p.ID, i])}
            onkeydown={(e) => {
              if (e.key === "Enter") w.connect([p.ID, i]);
            }}
          >
            <circle cx={xy.x} cy={xy.y} r="10" fill="transparent" />
            <circle
              cx={xy.x}
              cy={xy.y}
              r="4"
              stroke="currentColor"
              stroke-width="1.8"
              fill={String(w.start) === String([p.ID, i])
                ? "var(--accent)"
                : "var(--paper)"}
            />
            <text
              x={xy.x + 6}
              y={xy.y + 3}
              font-size="9"
              fill="var(--ink)"
              pointer-events="none"
            >
              {label}
            </text>
          </g>
        {/each}
      </g>
    {/each}
  </g>
</svg>

<style>
  .drawing {
    width: 100%;
    height: 100%;
    touch-action: none;
    overflow: visible;
  }
  .placing {
    cursor: crosshair;
  }
  [role="button"] {
    cursor: pointer;
  }
  [data-pin]:hover circle {
    stroke: var(--accent);
  }
  [data-part]:hover rect:first-of-type {
    stroke: var(--accent);
  }
</style>
