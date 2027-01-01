import type { Sheet } from "./model";
import type { Snapshot } from "./bridge";

// Short, low-level local annunciator signals. Audio starts only on opt-in.
export class Annunciator {
  private audio?: AudioContext;
  private last = new Map<number, number>();
  async enable() {
    this.audio ??= new AudioContext();
    await this.audio.resume();
  }
  reset() {
    this.last.clear();
  }
  update(sheet: Sheet, state: Snapshot) {
    const ctx = this.audio;
    if (!ctx || ctx.state !== "running") return;
    for (const p of sheet.parts) {
      if (p.Code < 1014 || p.Code > 1017) continue;
      if (!state.States[p.ID]?.Active) {
        this.last.delete(p.ID);
        continue;
      }
      const i = p.Code - 1014;
      const now = ctx.currentTime;
      if (now - (this.last.get(p.ID) ?? -1) < [0.65, 0.28, 0.45, 0.55][i])
        continue;
      this.last.set(p.ID, now);
      const osc = ctx.createOscillator(),
        gain = ctx.createGain();
      osc.type = i === 0 ? "sine" : i === 1 ? "square" : "triangle";
      osc.frequency.value = [1180, 310, 620, 192][i];
      if (i === 2) osc.frequency.linearRampToValueAtTime(1080, now + 0.36);
      gain.gain.setValueAtTime(0, now);
      gain.gain.linearRampToValueAtTime(0.025, now + 0.01);
      gain.gain.exponentialRampToValueAtTime(
        0.0001,
        now + [0.45, 0.2, 0.4, 0.37][i],
      );
      osc.connect(gain).connect(ctx.destination);
      osc.start(now);
      osc.stop(now + 0.46);
    }
  }
  close() {
    void this.audio?.close();
  }
}
