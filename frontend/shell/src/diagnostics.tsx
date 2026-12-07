import { useState } from "react";
import { Button } from "@campus-pulse/ui";
import { buildChecks, formatReport, getAuthToken, getConfig, runChecks } from "@campus-pulse/api";
import { currentRuntimeConfig } from "./runtime-config";

type CopyState = "idle" | "copied" | "failed";

async function serviceWorkerScripts(): Promise<string> {
  if (!("serviceWorker" in navigator)) return "unsupported";
  try {
    const registrations = await navigator.serviceWorker.getRegistrations();
    const scripts = registrations.map((registration) =>
      registration.active?.scriptURL ?? registration.waiting?.scriptURL ?? registration.installing?.scriptURL ?? "(unknown)");
    return scripts.length ? scripts.join(", ") : "none";
  } catch {
    return "unreadable";
  }
}

/** Probes everything sign-in depends on and renders it as text that can be pasted to whoever is debugging. */
async function collectReport(lastFailure: string | null): Promise<string> {
  const pageOrigin = window.location.origin;
  const { gatewayUrl } = getConfig();
  const gatewayOrigin = new URL(gatewayUrl, pageOrigin).origin;
  const remotes = currentRuntimeConfig()?.remotes ?? {};
  const results = await runChecks(buildChecks({ pageOrigin, gatewayUrl, remotes }), pageOrigin);
  const build = [
    `version=${import.meta.env.VITE_APP_VERSION ?? "unset"}`,
    `mode=${import.meta.env.MODE}`,
    `msw=${import.meta.env.VITE_USE_MSW !== "false"}`,
    `telemetry=${import.meta.env.VITE_TELEMETRY_ENABLED === "true"}`,
  ].join(" ");

  return formatReport([
    ["time", new Date().toISOString()],
    ["page", `${pageOrigin}${window.location.pathname}`],
    ["gateway in use", `${gatewayUrl} (${gatewayOrigin === pageOrigin ? "same origin as the page" : `cross-origin, served by ${gatewayOrigin}`})`],
    ["build", build],
    ["session token stored", getAuthToken() ? "yes" : "no"],
    ["service workers", await serviceWorkerScripts()],
    ["browser", navigator.userAgent],
    ...(lastFailure ? [["last sign-in failure", lastFailure] as const] : []),
  ], results);
}

export function ConnectionDiagnostics({ lastFailure }: { lastFailure: string | null }) {
  const [report, setReport] = useState<string | null>(null);
  const [running, setRunning] = useState(false);
  const [copyState, setCopyState] = useState<CopyState>("idle");

  async function run() {
    setRunning(true);
    setCopyState("idle");
    try {
      const text = await collectReport(lastFailure);
      console.info(text);
      setReport(text);
    } catch (error) {
      setReport(`Connection checks could not run: ${error instanceof Error ? error.message : String(error)}`);
    } finally {
      setRunning(false);
    }
  }

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      setCopyState("copied");
    } catch {
      setCopyState("failed");
    }
  }

  return (
    <div className="cp-diagnostics">
      <Button variant="ghost" size="sm" loading={running} onClick={() => void run()}>Run connection checks</Button>
      {report ? (
        <>
          <pre className="cp-diagnostics__report">{report}</pre>
          <Button variant="ghost" size="sm" onClick={() => void copy(report)}>
            {copyState === "copied" ? "Copied" : "Copy report"}
          </Button>
          {copyState === "failed" ? <p className="cp-muted">Copying was blocked — select the text above instead.</p> : null}
        </>
      ) : null}
    </div>
  );
}
