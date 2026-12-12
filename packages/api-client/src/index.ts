import type { components } from "../../contracts/schema";
export type DependencyStatus = Record<string, string>;
export type ServiceStatus = {
  status: components["schemas"]["Health"]["status"] | "unavailable";
  version: string | null;
  checks: DependencyStatus;
};

/** Fetches only the fixed management API endpoints from the server. */
export async function getServiceStatus(
  baseUrl = process.env.API_URL ?? "http://localhost:8080",
): Promise<ServiceStatus> {
  const unavailable: ServiceStatus = {
    status: "unavailable",
    version: null,
    checks: {},
  };
  try {
    const signal = AbortSignal.timeout(3000);
    const [health, version] = await Promise.all([
      fetch(new URL("/health/ready", baseUrl), { cache: "no-store", signal }),
      fetch(new URL("/version", baseUrl), { cache: "no-store", signal }).catch(
        () => null,
      ),
    ]);
    const data: unknown = await health.json();
    if (!data || typeof data !== "object" || !("status" in data))
      return unavailable;
    const raw = data as { status?: unknown; checks?: unknown };
    const checks: DependencyStatus = {};
    if (
      raw.checks &&
      typeof raw.checks === "object" &&
      !Array.isArray(raw.checks)
    ) {
      for (const [key, value] of Object.entries(raw.checks)) {
        if (typeof value === "string") checks[key] = value;
      }
    }
    let release: string | null = null;
    if (version?.ok) {
      const value: unknown = await version.json().catch(() => null);
      if (
        value &&
        typeof value === "object" &&
        "version" in value &&
        typeof value.version === "string"
      )
        release = value.version;
    }
    return {
      status: health.ok && raw.status === "healthy" ? "healthy" : "unhealthy",
      version: release,
      checks,
    };
  } catch {
    return unavailable;
  }
}
