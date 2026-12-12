import { getServiceStatus } from "@open-tag/api-client";
export const dynamic = "force-dynamic";
export async function GET() {
  return Response.json(await getServiceStatus(), {
    headers: { "Cache-Control": "no-store" },
  });
}
