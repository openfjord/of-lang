import babel from "@rolldown/plugin-babel";
import react, { reactCompilerPreset } from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The build goes into the Go module, where `of-lang ui` embeds it. In
// development, `pnpm dev` serves the app and passes /api to `of-lang ui`.
export default defineConfig({
  plugins: [react(), babel({ presets: [reactCompilerPreset()] })],
  build: {
    outDir: "../cli/internal/controller/internal/webapp/dist/app",
    emptyOutDir: true,
  },
  server: {
    proxy: { "/api": "http://127.0.0.1:7070" },
  },
});
