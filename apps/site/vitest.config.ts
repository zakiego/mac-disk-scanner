import { fileURLToPath } from "node:url"
import { defineConfig } from "vitest/config"

// The changelog check and the demo script run in node; nothing here needs a DOM.
export default defineConfig({
  resolve: { alias: { "@": fileURLToPath(new URL(".", import.meta.url)) } },
  test: { environment: "node" },
})
