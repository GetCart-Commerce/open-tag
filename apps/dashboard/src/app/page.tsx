import { AppShell } from "@open-tag/ui";
export const dynamic = "force-dynamic";
export default function Page() {
  return (
    <AppShell
      mode="dashboard"
      docsUrl={process.env.DOCS_URL || "http://localhost:3002"}
    />
  );
}
