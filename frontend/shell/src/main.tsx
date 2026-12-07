import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { getConfig } from "@campus-pulse/api";
import { initializeTelemetry } from "@campus-pulse/telemetry";
import { TelemetryNavigation } from "@campus-pulse/telemetry/react";
import { useAuth } from "./auth";
import { loadRuntimeConfig } from "./runtime-config";
import "@campus-pulse/ui/tokens.css";
import "@campus-pulse/ui/components.css";
import "./styles.css";

/**
 * The shell owns the MSW bootstrap for the composed app:
 * when remotes load through federation, their own main.tsx
 * never runs, so mocks must start here.
 */
async function bootstrap() {
  const config = await loadRuntimeConfig();
  window.__CP_RUNTIME_CONFIG__ = { gatewayUrl: config.gatewayUrl };
  console.info("[campus-pulse] startup", {
    page: window.location.origin,
    gatewayUrl: config.gatewayUrl,
    remotes: config.remotes,
    version: import.meta.env.VITE_APP_VERSION,
    mode: import.meta.env.MODE,
    msw: import.meta.env.VITE_USE_MSW !== "false",
    telemetry: import.meta.env.VITE_TELEMETRY_ENABLED === "true",
  });
  initializeTelemetry({
    gatewayUrl: getConfig().gatewayUrl,
    enabled: import.meta.env.VITE_TELEMETRY_ENABLED === "true",
    version: import.meta.env.VITE_APP_VERSION,
    environment: import.meta.env.MODE,
  });

  if (import.meta.env.VITE_USE_MSW !== "false") {
    const { worker } = await import("@campus-pulse/mocks/browser");
    await worker.start({ onUnhandledRequest: "bypass" });
  }

  const { default: App } = await import("./App");

  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        retry: 1,
        staleTime: 30_000,
        refetchOnWindowFocus: false,
      },
    },
  });

  // Automatically sign out when the API rejects the session JWT.
  window.addEventListener("cp:session-expired", () => {
    useAuth.getState().signOut();
  });

   // Clear cached data on sign-out or account change.
  useAuth.subscribe((state, previousState) => {
    if (
      previousState.user &&
      (
        state.user === null ||
        state.user.email !== previousState.user.email
      )
    ) {
      queryClient.clear();
    }
  });

  await useAuth.getState().restoreSession();

  const rootEl = document.getElementById("root");

  if (!rootEl) {
    throw new Error("#root element missing from index.html");
  }

  createRoot(rootEl).render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <TelemetryNavigation />
          <App />
        </BrowserRouter>
      </QueryClientProvider>
    </StrictMode>,
  );
}

void bootstrap().catch((error) => {
  console.error("Application startup failed", error);
  const root = document.getElementById("root");
  if (root) {
    const reason = error instanceof Error ? error.message : String(error);
    root.textContent = `Unable to start Campus Pulse. Please check the runtime configuration. (${reason})`;
  }
});