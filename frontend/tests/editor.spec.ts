import { test, expect } from "@playwright/test";
test("editor, temas y acento", async ({ page }) => {
  await page.route("**/accent.txt", (route) =>
    route.fulfill({ body: "#686bc6" }),
  );
  await page.goto("/");
  await page.getByTitle("Preferencias").click();
  await page.locator("dialog select").selectOption("Oscuro");
  await page.getByText("Usar el color de acento de Windows").click();
  await page.reload();
  await expect(page.locator(".shell")).toHaveClass(/dark/);
  await expect(page.locator(".shell")).toHaveCSS("--accent", "#686bc6");
  await page.locator('[aria-label="M1"]').click();
  await expect(page.locator(".inspector")).toContainText("Motor trifásico");
  await page.getByTitle("Cambiar tema").click();
  await expect(page.locator(".shell")).not.toHaveClass(/dark/);
  await page.getByPlaceholder("Buscar componente").fill("lampara");
  await expect(page.getByText("Lámpara")).toBeVisible();
  await page.getByTitle("Nuevo proyecto").click();
  await page.getByPlaceholder("Mi circuito").fill("Prueba");
  await page.getByText("Crear hoja").click();
  await expect(page.locator(".tabs")).toContainText("Prueba.cc");
});
