import { test, expect, type Page } from "@playwright/test";

const part = (page: Page, id: number) => page.locator(`[data-part="${id}"]`);
const start = (page: Page) =>
  page.getByTitle("Iniciar", { exact: true }).click();
const zoom = async (page: Page) =>
  parseInt(
    (await page.locator("footer").innerText()).match(/(\d+)%/)?.[1] ?? "0",
  );

for (const [id, name] of [
  [2, "automático"],
  [4, "relé térmico"],
] as const)
  test(`${name}: al quitar el fallo vuelve a conducir sin reiniciar`, async ({
    page,
  }) => {
    await page.goto("/");
    await start(page);
    await part(page, 8).click();
    const motor = part(page, 5);
    await expect(motor).toContainText("↻");
    await part(page, id).click();
    await expect(part(page, id)).toContainText("⚠");
    await expect(motor).not.toContainText("↻");
    await part(page, id).click();
    await expect(part(page, id)).not.toContainText("⚠");
    await expect(motor).toContainText("↻");
  });

test("detener retira los fallos provocados durante la simulación", async ({
  page,
}) => {
  await page.goto("/");
  await start(page);
  await part(page, 2).click();
  await expect(part(page, 2)).toContainText("⚠");
  await page.getByTitle("Detener").click();
  await start(page);
  await part(page, 8).click();
  await expect(part(page, 5)).toContainText("↻");
  await expect(part(page, 2)).not.toContainText("⚠");
});

test("cambiar de hoja también retira los fallos", async ({ page }) => {
  await page.goto("/");
  await start(page);
  await part(page, 2).click();
  await expect(part(page, 2)).toContainText("⚠");
  await page.getByTitle("Nuevo proyecto").click();
  await page.getByPlaceholder("Mi circuito").fill("Otra");
  await page.getByText("Crear hoja").click();
  await page.getByText("Marcha-paro.cc").click();
  await start(page);
  await part(page, 8).click();
  await expect(part(page, 5)).toContainText("↻");
});

test("un cortocircuito exige rearmar la protección", async ({ page }) => {
  await page.goto("/");
  await page.getByPlaceholder("Buscar componente").fill("19.5");
  await page.locator("button[data-code]").first().click();
  await page.locator('[data-pin="2-3"]').click();
  await page.locator('[data-pin="2-4"]').click();
  await start(page);
  await expect(part(page, 2)).toContainText("⚠");
  await part(page, 2).click();
  await expect(part(page, 2)).toContainText("⚠");
  await page.getByRole("button", { name: "Rearmar" }).click();
  await expect(part(page, 2)).toContainText("⚠");
});

test("vaciar un campo numérico no interrumpe la simulación", async ({
  page,
}) => {
  await page.goto("/");
  await start(page);
  await part(page, 8).click();
  // While running a click also operates the part, so undo its fault.
  await part(page, 2).click();
  await part(page, 2).click();
  await expect(part(page, 5)).toContainText("↻");
  const load = page.getByLabel(/^Carga/);
  await load.fill("");
  await expect(page.locator("footer")).toContainText("número entero");
  await load.fill("99");
  await expect(part(page, 2)).toContainText("⚠");
  await load.fill("0");
  await expect(part(page, 2)).not.toContainText("⚠");
  await expect(page.getByTitle("Pausar")).toBeVisible();
});

test("un pulsador accionado con el teclado vuelve al soltar la tecla", async ({
  page,
}) => {
  await page.goto("/");
  await start(page);
  await part(page, 8).focus();
  await page.keyboard.down("Enter");
  await page.keyboard.down("Enter");
  await expect(part(page, 5)).toContainText("↻");
  await expect(page.locator(".inspector")).toContainText("Accionar · 1");
  await page.keyboard.up("Enter");
  await expect(page.locator(".inspector")).toContainText("Accionar · 0");
  await expect(part(page, 5)).toContainText("↻");
});

test("deslizar no arrastra la ventana ni encadena paneles", async ({
  page,
}) => {
  await page.setViewportSize({ width: 900, height: 600 });
  await page.goto("/");
  const moved = () =>
    page.evaluate(() => [
      scrollY,
      document.documentElement.scrollTop,
      document.body.scrollTop,
      document.querySelector(".shell")!.getBoundingClientRect().top,
    ]);
  for (const target of ["aside", ".inspector", ".paper", ".tools", "footer"]) {
    await page.locator(target).first().hover();
    for (let i = 0; i < 4; i++) await page.mouse.wheel(0, 9000);
    expect(await moved()).toEqual([0, 0, 0, 0]);
  }
  const overscroll = await page.evaluate(() =>
    ["html", "aside", ".inspector", ".tabs"].map(
      (s) => getComputedStyle(document.querySelector(s)!).overscrollBehaviorY,
    ),
  );
  expect(overscroll).toEqual(["none", "contain", "contain", "contain"]);
});

test("el lienzo consume el gesto y gradúa el zoom del trackpad", async ({
  page,
}) => {
  await page.goto("/");
  await page.locator(".paper").hover();
  await page.mouse.wheel(80, 0);
  expect(await zoom(page)).toBe(100);
  for (let i = 0; i < 10; i++) await page.mouse.wheel(0, 4);
  await expect.poll(() => zoom(page)).toBe(96);
  await page.mouse.wheel(0, -100);
  await expect.poll(() => zoom(page)).toBe(106);
  const consumed = await page.locator(".paper").evaluate((paper) =>
    [false, true].map((ctrlKey) => {
      const e = new WheelEvent("wheel", {
        deltaY: 5,
        ctrlKey,
        bubbles: true,
        cancelable: true,
      });
      paper.dispatchEvent(e);
      return e.defaultPrevented;
    }),
  );
  expect(consumed).toEqual([true, true]);
});

test("deshacer no recupera un fallo de la simulación anterior", async ({
  page,
}) => {
  await page.goto("/");
  await start(page);
  await part(page, 2).click();
  await expect(part(page, 2)).toContainText("⚠");
  // Removing another part ends the run and stores the sheet for undo.
  await page.getByTitle("Pausar").click();
  await part(page, 5).click();
  await page.keyboard.press("Delete");
  await expect(part(page, 5)).toHaveCount(0);
  await page.getByTitle("Deshacer").click();
  await start(page);
  await part(page, 8).click();
  await expect(part(page, 5)).toContainText("↻");
});

test("una protección sin tensión no se muestra encendida", async ({ page }) => {
  await page.goto("/");
  const color = (id: number) =>
    part(page, id).evaluate(
      (node) => (node.parentElement as unknown as SVGGElement).style.color,
    );
  const green = "var(--green)",
    ink = "var(--ink)";
  await start(page);
  // The breaker is fed by the supply. The relay waits behind the contactor.
  await expect.poll(() => color(2)).toBe(green);
  expect(await color(4)).toBe(ink);
  await part(page, 8).click();
  await expect.poll(() => color(4)).toBe(green);
  await part(page, 7).click();
  await expect.poll(() => color(4)).toBe(ink);
  expect(await color(2)).toBe(green);
  await part(page, 4).click();
  await part(page, 4).click();
  await expect(page.locator(".inspector")).toContainText("Estado · Cerrado");
});
