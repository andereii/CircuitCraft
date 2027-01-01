import { test, expect } from "@playwright/test";

test("cada entrada selecciona una herramienta o crea un componente con inspector", async ({
  page,
}) => {
  test.setTimeout(90000);
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto("/");
  await page.getByTitle("Nuevo proyecto").click();
  await page.getByPlaceholder("Mi circuito").fill("Prueba");
  await page.getByText("Crear hoja").click();
  await expect(page.getByTitle("Paso de 50 ms")).toBeEnabled();
  const results = await page.evaluate(async () => {
    const entries =
      document.querySelectorAll<HTMLButtonElement>("button[data-code]");
    const canvas = document.querySelector<SVGSVGElement>(".drawing")!;
    const point = canvas.getBoundingClientRect();
    const counts = { tools: 0, devices: 0 };
    for (const button of entries) {
      const code = Number(button.dataset.code);
      button.click();
      await Promise.resolve();
      if (
        [1226, 1320, 1321].includes(code) ||
        (code >= 1901 && code <= 1910) ||
        (code >= 1912 && code <= 1916)
      ) {
        if (!document.querySelector('.tools button[title="Cable"].active'))
          throw Error("tool " + code);
        counts.tools++;
        continue;
      }
      canvas.dispatchEvent(
        new PointerEvent("pointerdown", {
          bubbles: true,
          clientX: point.x + 160,
          clientY: point.y + 160,
        }),
      );
      await Promise.resolve();
      const heading = document.querySelector(".inspector h3")?.textContent;
      if (
        !heading?.includes(Math.floor(code / 100) + "." + (code % 100)) ||
        document.querySelectorAll("[data-part]").length !== 1
      )
        throw Error("placement " + code + " " + heading);
      counts.devices++;
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "Delete" }));
      await Promise.resolve();
    }
    return counts;
  });
  expect(results).toEqual({ tools: 18, devices: 314 });
  expect(errors).toEqual([]);
});
