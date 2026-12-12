"use client";
import { Button, ErrorState } from "./primitives";

export function RouteError({ reset }: { reset: () => void }) {
  return (
    <main className="content">
      <ErrorState title="This page could not load">
        <Button onClick={reset}>Try again</Button>
      </ErrorState>
    </main>
  );
}
