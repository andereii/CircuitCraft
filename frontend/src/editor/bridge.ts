import type { Sheet } from "./model";
export type Memory = {
  Active: boolean;
  Fault: boolean;
  Count: number;
  Position: number;
  Direction: number;
  Bits: number;
  Rate: number;
};
export type Snapshot = {
  Time: number;
  States: Record<number, Memory>;
  Outputs: Record<string, boolean>;
  Signals: Record<number, number[]>;
  Error: string;
};
export const empty = (): Snapshot => ({
  Time: 0,
  States: {},
  Outputs: {},
  Signals: {},
  Error: "",
});
declare global {
  interface Window {
    Go: new () => {
      importObject: WebAssembly.Imports;
      run: (module: WebAssembly.Instance) => Promise<void>;
    };
    circuitCraftStep: (json: string) => string;
  }
}
export async function initialize() {
  const go = new window.Go();
  const bytes = await (await fetch("/engine/sim.wasm")).arrayBuffer();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  void go.run(instance);
}
export function step(
  sheet: Sheet,
  Previous: Snapshot,
  Inputs: Record<string, boolean>,
  Delta = 50,
): Snapshot {
  const Parts = sheet.parts.map(
    ({
      Channels,
      ID,
      Code,
      Ref,
      Link,
      Mode,
      On,
      Value,
      Off,
      Delay,
      Limit,
      Bank,
      Mask,
      Days,
      labels,
    }) => ({
      Channels,
      ID,
      Code,
      Ref,
      Link,
      Mode,
      On,
      Value,
      Off,
      Delay,
      Limit,
      Bank,
      Mask,
      Days,
      Pins: labels.length,
    }),
  );
  for (const part of Parts) {
    for (const key of [
      "Bank",
      "Mask",
      "Delay",
      "Off",
      "Limit",
      "Value",
      "Days",
    ] as const) {
      const value = part[key];
      if (!Number.isSafeInteger(value) || Math.abs(value) > 10000000)
        throw Error("frame");
    }
  }
  const result = JSON.parse(
    window.circuitCraftStep(
      JSON.stringify({
        Version: 1,
        Parts,
        Wires: sheet.wires,
        Previous,
        Inputs,
        Delta,
      }),
    ),
  );
  if (!result.States) throw Error("frame");
  return result;
}
