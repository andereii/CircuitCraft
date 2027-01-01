import { test, expect } from "@playwright/test";
test("editor, temas y acento", async ({ page }) => {
  await page.route("**/accent.txt", (route) =>
    route.fulfill({ body: "#686bc6" }),
  );
  await page.goto("/");
  await page.getByTitle("Preferencias").click();
  await page.getByRole("combobox", { name: /^Tema/ }).selectOption("Oscuro");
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
test("idioma persistente sin alterar el circuito", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel(/^Referencia/).fill("KM7");
  await page.getByTitle("Preferencias").click();
  await page.getByRole("combobox", { name: /^Idioma/ }).selectOption("en");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await page.getByTitle("Close").click();
  await expect(page.getByLabel(/^Reference/)).toHaveValue("KM7");
  await expect(page.locator(".drawing")).toContainText("CONTROL");
  await page.getByPlaceholder("Search components").fill("lamp");
  await expect(
    page.getByRole("button", { name: "Lamp", exact: true }),
  ).toBeVisible();
  await page.reload();
  await page.getByTitle("Preferences").click();
  await page.getByRole("combobox", { name: /^Language/ }).selectOption("es");
  await expect(page.locator("html")).toHaveAttribute("lang", "es");
  await expect(page.locator("dialog h2")).toContainText("Preferencias");
});
test("las etiquetas caben en la biblioteca en ambos idiomas", async ({
  page,
}) => {
  await page.goto("/");
  for (const lang of ["es", "en"]) {
    await page.getByTitle("Preferencias").click();
    await page.locator("dialog select").first().selectOption(lang);
    await page.keyboard.press("Escape");
    await expect(page.locator("html")).toHaveAttribute("lang", lang);
    for (const [width, height] of [
      [900, 600],
      [1400, 900],
    ]) {
      await page.setViewportSize({ width, height });
      for (const colorScheme of ["light", "dark"] as const) {
        await page.emulateMedia({ colorScheme });
        await expect(page.locator("aside button[data-code]")).toHaveCount(332);
        const overflow = await page
          .locator("aside, aside button[data-code]")
          .evaluateAll((nodes) =>
            nodes
              .filter((n) => n.scrollWidth > n.clientWidth + 2)
              .map((n) => n.textContent?.trim()),
          );
        expect(overflow).toEqual([]);
      }
    }
  }
});
