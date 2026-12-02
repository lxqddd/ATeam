import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";
import { devContentSecurityPolicy } from "./src/lib/devCsp.ts";

const port = Number(process.env.WAILS_VITE_PORT) || 9245;

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port,
    strictPort: true,
    headers: {
      "Content-Security-Policy": devContentSecurityPolicy(port),
    },
  },
  plugins: [react(), tailwindcss(), wails("./bindings")],
});
