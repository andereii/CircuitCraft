import { defineConfig } from "@playwright/test";
export default defineConfig({
  webServer: {
    command: "npm run dev -- --port 5187 --strictPort",
    url: "http://localhost:5187",
  },
  use: { baseURL: "http://localhost:5187" },
});
