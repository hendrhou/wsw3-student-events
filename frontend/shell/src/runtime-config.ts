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

let loadedConfig: RuntimeConfig | null = null;

/** The configuration the shell started with; null until bootstrap has loaded it. */
export function currentRuntimeConfig(): RuntimeConfig | null {
  return loadedConfig;
}

async function readConfig(response: Response): Promise<RuntimeConfig> {
  try {
    return await response.json() as RuntimeConfig;
  } catch {
    throw new Error("/config.json is not valid JSON — the web server may be answering with a fallback page");
  }
}

export async function loadRuntimeConfig(): Promise<RuntimeConfig> {
  const response = await fetch("/config.json", {
    cache: "no-store",
  });

  if (!response.ok) {
    throw new Error(`Unable to load runtime configuration (HTTP ${response.status} from /config.json)`);
  }

  const config = await readConfig(response);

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

  loadedConfig = config;
  return config;
}
