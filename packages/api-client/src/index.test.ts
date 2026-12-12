import { afterEach, describe, expect, it, vi } from "vitest";
import { getServiceStatus } from "./index";

afterEach(() => vi.unstubAllGlobals());
describe("management API status", () => {
  it("returns healthy dependency details and version", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: URL) =>
        url.pathname === "/health/ready"
          ? new Response(
              JSON.stringify({
                status: "healthy",
                checks: { postgres: "healthy" },
              }),
            )
          : new Response(JSON.stringify({ version: "0.1.0" })),
      ),
    );
    await expect(getServiceStatus("http://api:8080")).resolves.toEqual({
      status: "healthy",
      checks: { postgres: "healthy" },
      version: "0.1.0",
    });
  });
  it("preserves unhealthy status when readiness returns 503", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: URL) =>
        url.pathname === "/health/ready"
          ? new Response(
              JSON.stringify({
                status: "unhealthy",
                checks: { postgres: "unhealthy" },
              }),
              { status: 503 },
            )
          : new Response(JSON.stringify({ version: "0.1.0" })),
      ),
    );
    expect((await getServiceStatus("http://api:8080")).status).toBe(
      "unhealthy",
    );
  });
  it("keeps readiness when version metadata is invalid", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: URL) =>
        url.pathname === "/health/ready"
          ? new Response(JSON.stringify({ status: "healthy" }))
          : new Response("invalid JSON"),
      ),
    );
    expect((await getServiceStatus("http://api:8080")).status).toBe("healthy");
  });
  it("reports unavailable when the service cannot be reached", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("offline")));
    await expect(getServiceStatus("http://api:8080")).resolves.toEqual({
      status: "unavailable",
      checks: {},
      version: null,
    });
  });
});
