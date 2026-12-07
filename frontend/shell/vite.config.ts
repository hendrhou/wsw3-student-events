import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import { federation } from "@module-federation/vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");

  return {
    plugins: [
      react(),
      {
        name: "campus-pulse-runtime-config",
        apply: "build",
        generateBundle() {
          const remoteEntry = (url: string) =>
            `${url.replace(/\/+$/, "")}/remoteEntry.js`;

          this.emitFile({
            type: "asset",
            fileName: "config.json",
            source: JSON.stringify({
              gatewayUrl: env.VITE_GATEWAY_URL ?? "/api",
              remotes: {
                eventsMfe: remoteEntry(env.VITE_EVENTS_MFE_URL ?? "http://localhost:5001"),
                participationMfe: remoteEntry(env.VITE_PARTICIPATION_MFE_URL ?? "http://localhost:5002"),
                credentialsMfe: remoteEntry(env.VITE_CREDENTIALS_MFE_URL ?? "http://localhost:5003"),
                peopleMfe: remoteEntry(env.VITE_PEOPLE_MFE_URL ?? "http://localhost:5004"),
              },
            }, null, 2),
          });
        },
      },
      federation({
        name: "shell",
        remotes: {},
        shareStrategy: "loaded-first",
        shared: {
          "@campus-pulse/contracts": { singleton: true },
          react: { singleton: true },
          "react-dom": { singleton: true },
          "react-router-dom": { singleton: true },
          "@tanstack/react-query": { singleton: true },
        },
      }),
    ],
    server: {
      proxy: {
        "/api": {
          target: env.VITE_GATEWAY_PROXY_TARGET ?? "http://localhost:8000",
          changeOrigin: true,
        },
      },
    },
    build: {
      target: "chrome89",
    },
  };
});
