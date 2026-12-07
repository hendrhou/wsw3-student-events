export interface FrontendConfig {
  gatewayUrl: string;
}

declare global {
  interface Window {
    __CP_RUNTIME_CONFIG__?: FrontendConfig;
  }
}

export function getConfig(): FrontendConfig {
  const gatewayUrl =
    (typeof window !== "undefined"
      ? window.__CP_RUNTIME_CONFIG__?.gatewayUrl
      : undefined)
    ?? import.meta.env.VITE_GATEWAY_URL
    ?? "/api";

  if (typeof gatewayUrl !== "string" || !gatewayUrl.trim()) {
    throw new Error("gatewayUrl must be a non-empty string");
  }

  return { gatewayUrl: gatewayUrl.trim().replace(/\/+$/, "") };
}

export function resetConfigForTests(): void {
  if (typeof window !== "undefined") {
    delete window.__CP_RUNTIME_CONFIG__;
  }
}
