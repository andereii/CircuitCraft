import { test, expect } from "@playwright/test";
import { LocalBus, packet } from "../src/virtualIO";
test("el puerto de planta rechaza escrituras antiguas, direcciones incorrectas y paquetes incompletos", () => {
  const bus = new LocalBus();
  const frame = packet("I", 1, 0, { "I0.0": true });
  expect(bus.write(frame)).toBe(true);
  expect(bus.write(frame)).toBe(false);
  expect(bus.write({ ...frame, sequence: 2, signals: { "Q0.0": true } })).toBe(
    false,
  );
  expect(bus.sample()["I0.0"]).toBe(true);
  expect(bus.write(packet("I", 2, 50, {}))).toBe(true);
  expect(bus.sample()).toEqual({});
  bus.publish(100, { "Q0.2": true, KM1: true });
  expect(bus.read().signals).toEqual({ "Q0.2": true });
  bus.reset();
  expect(bus.read().signals).toEqual({});
});
