// Plant-facing API. No dependency on the editor, DOM, Wails or Go transport.
export type Direction = "I" | "Q";
export type Signals = Readonly<Record<string, boolean>>;
export type Packet = Readonly<{
  version: 1;
  direction: Direction;
  sequence: number;
  timeMs: number;
  signals: Signals;
}>;
export type PlantPort = {
  read(): Packet;
  write(frame: Packet): boolean;
};
export function packet(
  direction: Direction,
  sequence: number,
  timeMs: number,
  values: Signals,
): Packet {
  const signals = Object.fromEntries(
    Object.entries(values).filter(
      ([name, v]) =>
        name.startsWith(direction) &&
        /^[IQ](0|[1-9]\d{0,2})\.[0-7]$/.test(name) &&
        typeof v === "boolean",
    ),
  );
  return Object.freeze({
    version: 1,
    direction,
    sequence,
    timeMs,
    signals: Object.freeze(signals),
  });
}

// Whole snapshots replace previous levels. A missing input means low.
export class LocalBus implements PlantPort {
  private inputs: Packet = packet("I", 0, 0, {});
  private outputs: Packet = packet("Q", 0, 0, {});
  read() {
    return this.outputs;
  }
  write(frame: Packet) {
    if (
      !frame ||
      frame.version !== 1 ||
      frame.direction !== "I" ||
      !Number.isSafeInteger(frame.sequence) ||
      frame.sequence <= this.inputs.sequence ||
      !Number.isSafeInteger(frame.timeMs) ||
      frame.timeMs < 0 ||
      !frame.signals ||
      typeof frame.signals !== "object" ||
      Array.isArray(frame.signals)
    )
      return false;
    const candidate = packet("I", frame.sequence, frame.timeMs, frame.signals);
    if (
      Object.keys(candidate.signals).length !==
      Object.keys(frame.signals).length
    )
      return false;
    this.inputs = candidate;
    return true;
  }
  sample() {
    return this.inputs.signals;
  }
  publish(timeMs: number, signals: Signals) {
    this.outputs = packet("Q", this.outputs.sequence + 1, timeMs, signals);
  }
  reset() {
    this.inputs = packet("I", 0, 0, {});
    this.publish(0, {});
  }
}
