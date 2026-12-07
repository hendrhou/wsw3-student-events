import { registerRemotes } from "@module-federation/runtime";

const remoteNames = [
  "eventsMfe",
  "participationMfe",
  "credentialsMfe",
  "peopleMfe",
] as const;

export interface RuntimeConfig {
  gatewayUrl: string;
  remotes: Record<(typeof remoteNames)[number], string>;
}

export async function loadRuntimeConfig(): Promise<RuntimeConfig> {
  const response = await fetch("/config.json", {
    cache: "no-store",
  });

  if (!response.ok) {
    throw new Error("Unable to load runtime configuration");
  }

  const config = await response.json() as RuntimeConfig;

  if (typeof config.gatewayUrl !== "string" || !config.gatewayUrl.trim()) {
    throw new Error("Invalid gatewayUrl");
  }

  for (const name of remoteNames) {
    const entry = config.remotes?.[name];

    if (typeof entry !== "string" || !entry.trim()) {
      throw new Error(`Missing remote configuration: ${name}`);
    }

    const url = new URL(entry, window.location.origin);

    if (!["http:", "https:"].includes(url.protocol)) {
      throw new Error(`Invalid remote URL: ${name}`);
    }
  }

  registerRemotes(
    remoteNames.map((name) => ({
      name,
      entry: config.remotes[name],
      type: "module",
    })),
    { force: true },
  );

  return config;
}
