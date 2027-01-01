import { test, expect, type Page } from "@playwright/test";

async function blank(page: Page) {
  await page.goto("/");
  await page.getByTitle("Nuevo proyecto").click();
  await page.getByPlaceholder("Mi circuito").fill("Bornes");
  await page.getByText("Crear hoja").click();
}
async function place(page: Page, code: string, x: number, y: number) {
  await page.getByPlaceholder("Buscar componente").fill(code);
  await page.locator("button[data-code]").first().click();
  await page.locator(".drawing").click({ position: { x, y } });
}

test("los bornes no se solapan, siguen la rejilla y caben en su componente", async ({
  page,
}) => {
  await page.goto("/");
  const faults = await page.evaluate(async () => {
    const model = "/src/editor/model.ts";
    const layout = "/src/editor/terminals.ts";
    const { catalog } = await import(model);
    const { terminal, span } = await import(layout);
    const found: string[] = [];
    for (const { code, pins, group } of catalog) {
      const sizes = [pins.length];
      if (group === 9 && ![907, 908].includes(code)) sizes.push(3);
      if ([1201, 1202, 1204, 1205, 1206].includes(code)) sizes.push(4, 5, 6);
      for (const n of sizes) {
        const points = Array.from({ length: n }, (_, i) =>
          terminal(code, n, i),
        );
        const unique = new Set(points.map(({ x, y }) => x + "," + y));
        if (unique.size !== n) found.push(code + " overlap");
        if (points.some(({ x }) => x % 12)) found.push(code + " grid");
        if (points.some(({ x }) => Math.abs(x) > span(code, n) / 2 - 6))
          found.push(code + " width");
      }
    }
    return found;
  });
  expect(faults).toEqual([]);
});

test("los dos extremos de cada polo o bobina quedan enfrentados", async ({
  page,
}) => {
  await page.goto("/");
  const faults = await page.evaluate(async () => {
    const model = "/src/editor/model.ts";
    const layout = "/src/editor/terminals.ts";
    const { item } = await import(model);
    const { terminal } = await import(layout);
    // Terminal indices that the engine bridges or energizes together.
    const poles = [0, 1, 2].map((i) => [i, i + 3]);
    const auxiliaries = [...poles, [6, 7], [8, 9]];
    const pairs: Record<number, number[][]> = {
      120: [[0, 1]],
      304: poles,
      308: poles,
      403: poles,
      604: poles,
      1101: [
        [0, 1],
        [2, 3],
      ],
      1103: [...poles, [6, 7]],
      1104: [...poles, [6, 7]],
      1109: [
        [0, 2],
        [1, 3],
        [4, 5],
      ],
      1111: [
        [0, 1],
        [2, 3],
      ],
      1112: [[0, 1]],
      1705: auxiliaries,
      1706: auxiliaries,
      1709: [0, 2, 4, 6, 8, 10].map((i) => [i, i + 1]),
      1710: [
        [0, 1],
        [2, 3],
      ],
      1713: [[0, 1]],
      1719: [0, 2, 4, 6].map((i) => [i, i + 1]),
      1809: [0, 2, 4, 6, 8, 10].map((i) => [i, i + 1]),
    };
    return Object.entries(pairs).flatMap(([key, list]) =>
      list
        .filter(([a, b]) => {
          const n = item(Number(key)).pins.length;
          const p = terminal(Number(key), n, a);
          const q = terminal(Number(key), n, b);
          return p.x !== q.x || p.y !== -q.y;
        })
        .map((pair) => key + ":" + pair),
    );
  });
  expect(faults).toEqual([]);
});

test("cada borne llega al dibujo de su símbolo", async ({ page }) => {
  test.setTimeout(90000);
  await blank(page);
  const faults = await page.evaluate(async () => {
    const canvas = document.querySelector<SVGSVGElement>(".drawing")!;
    const box = canvas.getBoundingClientRect();
    const found: string[] = [];
    let checked = 0;
    for (const button of document.querySelectorAll<HTMLButtonElement>(
      "button[data-code]",
    )) {
      button.click();
      await Promise.resolve();
      canvas.dispatchEvent(
        new PointerEvent("pointerdown", {
          bubbles: true,
          clientX: box.x + box.width / 2,
          clientY: box.y + box.height / 2,
        }),
      );
      await Promise.resolve();
      const part = document.querySelector<SVGGElement>("[data-part]");
      if (!part) continue; // Wire tools do not create a part.
      const code = button.dataset.code;
      const shapes = [
        ...part.querySelectorAll<SVGGeometryElement>(
          ":scope > g :is(path:not([data-lead]), rect, circle, ellipse)",
        ),
      ];
      const leads = [
        ...part.querySelectorAll<SVGPathElement>("path[data-lead]"),
      ];
      const pins = [...document.querySelectorAll("[data-pin] circle")]
        .filter((_, i) => i % 2)
        .map((c) => [
          Number(c.getAttribute("cx")),
          Number(c.getAttribute("cy")),
        ]);
      const junction = pins.length === 1 && !pins[0][1];
      if (!junction && leads.length !== pins.length)
        found.push(code + " leads");
      leads.forEach((lead, i) => {
        const start = lead.getPointAtLength(0);
        if (Math.hypot(start.x - pins[i][0], start.y - pins[i][1]) > 0.01)
          found.push(code + " terminal " + i);
        const end = lead
          .getPointAtLength(lead.getTotalLength())
          .matrixTransform(lead.getScreenCTM()!);
        const touches = shapes.some((shape) => {
          const local = end.matrixTransform(shape.getScreenCTM()!.inverse());
          return shape.isPointInStroke(local) || shape.isPointInFill(local);
        });
        if (!touches) found.push(code + " loose lead " + i);
        checked++;
      });
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "Delete" }));
      await Promise.resolve();
    }
    if (checked < 900) found.push("only " + checked + " leads checked");
    return found;
  });
  expect(faults).toEqual([]);
});

test("un detector NC en reposo se dibuja cerrado también al simular", async ({
  page,
}) => {
  await blank(page);
  await expect(page.getByTitle("Paso de 50 ms")).toBeEnabled();
  await place(page, "9.2", 260, 200);
  const drawing = () =>
    page
      .locator("[data-part] path")
      .evaluateAll((paths) => paths.map((p) => p.getAttribute("d")));
  const resting = await drawing();
  await page.getByTitle("Paso de 50 ms").click();
  expect(await drawing()).toEqual(resting);
});

test("una conexión sobre el lienzo queda donde se pulsa", async ({ page }) => {
  await blank(page);
  await place(page, "1.1", 200, 120);
  await page.getByPlaceholder("Buscar componente").fill("19.5");
  await page.locator("button[data-code]").first().click();
  await page.locator('[data-pin="12-0"]').click();
  const canvas = (await page.locator(".drawing").boundingBox())!;
  const target = { x: 320, y: 300 };
  await page.locator(".drawing").click({ position: target });
  const junction = (await page
    .locator('[data-pin="13-0"] circle')
    .last()
    .boundingBox())!;
  const x = junction.x + junction.width / 2 - canvas.x;
  const y = junction.y + junction.height / 2 - canvas.y;
  expect(Math.hypot(x - target.x, y - target.y)).toBeLessThan(12);
  await expect(page.getByRole("button", { name: "Cable 1" })).toHaveCount(1);
});
