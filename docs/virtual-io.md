# Virtual I/O v1

A future plant frontend only needs [PlantPort](../frontend/src/virtualIO.ts). The controller owns a LocalBus instance per active workspace. The bus has no DOM, Svelte, file, network or equipment dependency. The current transport runs in the same process. A future transport can carry the two packet types without serializing circuit geometry, Go memory or UI objects.

## One scan

1. The plant calls `write` with a full input snapshot. The first sequence is 1. Missing inputs fall low.
2. The controller samples the latest accepted inputs at the start of a 50 ms virtual scan. Local input overrides take precedence.
3. The [Go model](../internal/sim/scan.go) evaluates contacts, logic and state. The editor publishes the resulting Q image. If a scan fails, its output image is empty.
4. The plant calls `read()` to obtain the most recent immutable output snapshot. Output sequence numbers are independent from input sequence numbers.

```json
{"version":1,"direction":"I","sequence":1,"timeMs":0,"signals":{"I0.0":true}}
```

For a controller that maps I0.0 to Q0.1 a possible response is

```json
{"version":1,"direction":"Q","sequence":1,"timeMs":50,"signals":{"Q0.1":true}}
```

Addresses use an I or Q prefix, a decimal byte index and a bit in 0–7. The UI exposes banks 0–127. Packets must carry booleans, integer virtual milliseconds and strictly increasing input sequences. Stale input, an incorrect direction, invalid keys and unsupported versions return false without changing the previous image. Switching sheets resets the input session. Stopping clears outputs and keeps the plant inputs.

Use `PlantPort` as the dependency of a plant model. Keep the editor's `Frame` and `Snapshot` private to its engine adapter. The current browser build compiles Go to WebAssembly with the Go toolchain, including its matching runtime. No network or serial device is opened. Independent processes will require a transport adapter and a session handshake.
