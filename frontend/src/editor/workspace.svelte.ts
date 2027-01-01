import { Annunciator } from "./sound";
import { LocalBus } from "../virtualIO";
import {
  cableColors,
  device,
  example,
  isProtection,
  isTransient,
  item,
  reference,
  toolCode,
  type Pin,
  type Part,
  type Sheet,
} from "./model";
import { empty, hasValidNumbers, step, initialize } from "./bridge";
const snap = (v: number) => Math.round(v / 12) * 12;
export class Workspace {
  sheets = $state<Sheet[]>([example()]);
  index = $state(0);
  sheet = $derived(this.sheets[this.index]);
  selected = $state(10);
  part = $derived(this.sheet.parts.find((p) => p.ID === this.selected));
  wire = $state(-1);
  start = $state<Pin | null>(null);
  palette = $state(0);
  cable = $state(1905);
  thickness = $state(2);
  color = $state("#3270ce");
  tool = $state("select");
  zoom = $state(100);
  dx = $state(0);
  dy = $state(0);
  grid = $state(true);
  running = $state(false);
  ready = $state(false);
  failure = $state("");
  state = $state.raw(empty());
  inputs = $state<Record<string, boolean>>({});
  undo = $state<string[]>([]);
  redo = $state<string[]>([]);
  next = 12;
  readonly bus = new LocalBus();
  readonly audio = new Annunciator();
  sound = $state(false);
  async toggleSound() {
    if (!this.sound) {
      try {
        await this.audio.enable();
      } catch {
        this.failure = "audio";
        return;
      }
    }
    this.sound = !this.sound;
  }
  async load() {
    try {
      await initialize();
      this.ready = true;
    } catch {
      this.failure = "engine";
    }
  }
  tick() {
    if (!this.ready) return;
    // Hold virtual time instead of aborting while the user edits a number.
    if (!hasValidNumbers(this.sheet.parts)) {
      this.failure = "number";
      return;
    }
    try {
      this.state = step(this.sheet, this.state, {
        ...this.bus.sample(),
        ...this.inputs,
      });
      this.bus.publish(
        this.state.Time,
        this.state.Error ? {} : this.state.Outputs,
      );
      if (this.sound && !this.state.Error)
        this.audio.update(this.sheet, this.state);
      this.failure = this.state.Error;
      if (this.failure) this.running = false;
    } catch {
      this.bus.publish(this.state.Time, {});
      this.failure = "frame";
      this.running = false;
    }
  }
  /** Ends the run. Faults and presses made during it do not outlive it. */
  stop() {
    this.running = false;
    if (this.state.Time)
      for (const p of this.sheet.parts) if (isTransient(p.Code)) p.On = false;
    this.state = empty();
    this.bus.publish(0, {});
    this.audio.reset();
    this.failure = this.ready ? "" : this.failure;
  }
  toggle() {
    if (!this.ready) return;
    this.cancel();
    this.running = !this.running;
    if (this.running) this.tick();
  }
  cancel() {
    this.tool = "select";
    this.start = null;
    this.palette = 0;
  }
  fit() {
    this.dx = 0;
    this.dy = 0;
    this.zoom = 100;
  }
  open(i: number) {
    this.stop();
    this.index = i;
    this.cancel();
    this.fit();
    this.selected = 0;
    this.wire = -1;
    this.undo = [];
    this.redo = [];
    this.inputs = {};
    this.bus.reset();
  }
  create(name: string) {
    this.sheets.push({ title: name + ".cc", parts: [], wires: [] });
    this.open(this.sheets.length - 1);
  }
  /** Sheet for the history, without the faults and presses of a live run. */
  private snapshot() {
    const { parts, ...sheet } = this.sheet;
    return JSON.stringify({
      ...sheet,
      parts: parts.map((p) =>
        this.state.Time && isTransient(p.Code) ? { ...p, On: false } : p,
      ),
    });
  }
  history(back: boolean) {
    const from = back ? this.undo : this.redo,
      to = back ? this.redo : this.undo;
    const text = from.pop();
    if (!text) return;
    to.push(this.snapshot());
    this.sheets[this.index] = JSON.parse(text);
    this.cancel();
    this.selected = 0;
    this.wire = -1;
    this.stop();
  }
  save() {
    const data = this.snapshot();
    if (data !== this.undo.at(-1)) {
      this.undo.push(data);
      if (this.undo.length > 80) this.undo.shift();
    }
    this.redo = [];
  }
  pick(code: number) {
    this.cancel();
    if (code >= 1901 && code <= 1904) {
      this.thickness = code - 1900;
      this.tool = "wire";
      return;
    }
    if (toolCode(code)) {
      this.tool = "wire";
      this.cable = code;
      return;
    }
    this.tool = "place";
    this.palette = code;
  }
  place(x: number, y: number) {
    if (!this.palette) return;
    this.save();
    this.stop();
    const c = this.palette,
      p = device(
        this.next++,
        c,
        reference(c, this.sheet.parts),
        snap(x),
        snap(y),
      );
    this.sheet.parts.push(p);
    this.selected = p.ID;
    this.wire = -1;
    this.cancel();
  }
  remove() {
    if (!this.part && this.wire < 0) return;
    this.save();
    this.stop();
    if (this.wire >= 0) {
      const group = this.sheet.wires[this.wire].bundle;
      this.sheet.wires = this.sheet.wires.filter((w, i) =>
        group ? w.bundle !== group : i !== this.wire,
      );
    } else {
      this.sheet.parts = this.sheet.parts.filter((p) => p.ID !== this.selected);
      this.sheet.wires = this.sheet.wires.filter(
        (w) => w.A[0] !== this.selected && w.B[0] !== this.selected,
      );
    }
    this.selected = 0;
    this.wire = -1;
    this.cancel();
  }
  resize(p: Part, labels: string[]) {
    this.save();
    this.stop();
    this.cancel();
    this.sheet.wires = this.sheet.wires.filter((w) =>
      [w.A, w.B].every(([id, i]) => id !== p.ID || i < labels.length),
    );
    p.labels = labels;
  }
  connect(end: Pin) {
    if (this.running) return;
    if (!this.start) {
      this.start = end;
      return;
    }
    const start = this.start;
    if (String(start) === String(end)) {
      this.start = null;
      return;
    }
    const code = this.cable;
    const multi = code >= 1912 && code <= 1916;
    const count = multi ? 3 : 1;
    const bundle = multi ? this.next++ : 0;
    const pin = (a: Pin, i: number): Pin => [a[0], a[1] + i];
    if (
      [start, end].some(
        ([id, i]) =>
          i + count >
          (this.sheet.parts.find((p) => p.ID === id)?.labels.length ?? 0),
      )
    ) {
      this.failure = "pins";
      this.start = null;
      return;
    }
    this.save();
    this.stop();
    for (let i = 0; i < count; i++) {
      const A = pin(start, i),
        B = pin(end, [1913, 1915].includes(code) ? 2 - i : i);
      if (
        this.sheet.wires.some(
          (w) =>
            String([w.A, w.B]) === String([A, B]) ||
            String([w.B, w.A]) === String([A, B]),
        )
      )
        continue;
      this.sheet.wires.push({
        A,
        B,
        width: code === 1916 ? 4 : this.thickness,
        color: code === 1910 ? this.color : (cableColors[code] ?? ""),
        horizontal: code === 1914 || code === 1915,
        bundle,
      });
    }
    this.start = null;
  }
  /** Clears a retained trip. It returns at once if its cause is still there. */
  private rearm(p: Part) {
    const memory = this.state.States[p.ID];
    this.state = {
      ...this.state,
      States: {
        ...this.state.States,
        [p.ID]: { ...memory, Fault: false, Latched: false },
      },
    };
  }
  needsRearm(p: Part) {
    return isProtection(p.Code) && !p.On && !!this.state.States[p.ID]?.Fault;
  }
  operate(p: Part) {
    if (this.needsRearm(p)) this.rearm(p);
    else if (p.Code === 814 || p.Code === 815) p.Value = (p.Value + 1) % 3;
    else if (p.Code === 1225) p.Value = (p.Value + 1) % 16;
    else if (p.Code === 1719 || p.Code === 1819) p.Value ^= 1;
    else if (
      [2, 3, 4, 7, 8, 9, 16, 17, 18].includes(item(p.Code).group) ||
      [
        604, 605, 606, 607, 608, 609, 610, 611, 612, 613, 614, 1109, 1110, 1220,
        1301, 1302, 1303, 1304, 1403, 1406, 1512, 1513,
      ].includes(p.Code)
    )
      p.On = !p.On;
    if (!this.running && this.state.Time) this.tick();
  }
  get hint() {
    return this.palette ? item(this.palette) : undefined;
  }
}
