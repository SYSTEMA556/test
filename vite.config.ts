import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

export default defineConfig({
  plugins: [svelte()],
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:3000",      // Fiber 側
        changeOrigin: true,
        rewrite: p => p.replace(/^\/api/, ""),// /api プレフィクス除去
      },
    },
    port: 5173,                               // 既定ポート :contentReference[oaicite:5]{index=5}
  },
});
