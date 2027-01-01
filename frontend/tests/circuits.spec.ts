import { test, expect } from "@playwright/test";
test("Marcha, mantenimiento y parada del motor en el ejemplo", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByTitle("Iniciar", { exact: true }).click();
  const motor = page.locator('[data-part="5"]');
  await expect(motor).not.toContainText("↻");
  await page.locator('[data-part="8"]').click();
  await expect(motor).toContainText("↻");
  await page.getByTitle("Pausar").click();
  await expect(motor).toContainText("↻");
  await page.getByTitle("Iniciar", { exact: true }).click();
  await page.locator('[data-part="7"]').click();
  await expect(motor).not.toContainText("↻");
});
test("Inserción, cableado, deshacer y E/S local", async ({ page }) => {
  await page.goto("/");
  await page.getByTitle("Nuevo proyecto").click();
  await page.getByPlaceholder("Mi circuito").fill("IO");
  await page.getByText("Crear hoja").click();
  const canvas = page.locator(".drawing");
  for (const [code, y] of [
    ["15.1", 120],
    ["15.2", 340],
  ] as const) {
    await page.getByPlaceholder("Buscar componente").fill(code);
    await page.locator("button[data-code]").first().click();
    await canvas.click({ position: { x: 260, y } });
  }
  await expect(page.locator("[data-part]")).toHaveCount(2);
  await page.locator('[data-pin="12-0"]').click();
  await page.locator('[data-pin="13-1"]').click();
  await expect(canvas.getByRole("button", { name: "Cable 1" })).toHaveCount(1);
  await page.getByTitle("Deshacer").click();
  await expect(canvas.getByRole("button", { name: "Cable 1" })).toHaveCount(0);
  await page.getByTitle("Rehacer").click();
  await page.locator('[data-part="13"]').click();
  await page.getByRole("button", { name: "I0.0", exact: true }).click();
  await page.getByTitle("Paso de 50 ms").click();
  await expect(page.getByText("Q0.1 · 1", { exact: true })).toBeVisible();
});
