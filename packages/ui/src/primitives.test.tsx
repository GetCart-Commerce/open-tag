import React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import {
  Alert,
  Button,
  Dialog,
  Dropdown,
  Input,
  Label,
  Skeleton,
  Toast,
} from "./primitives";

describe("shared interface primitives", () => {
  it("renders form fields and buttons with their accessible attributes", () => {
    const html = renderToStaticMarkup(
      <>
        <Label htmlFor="name">Name</Label>
        <Input id="name" required />
        <Button>Save</Button>
      </>,
    );
    expect(html).toContain('for="name"');
    expect(html).toContain('id="name"');
    expect(html).toContain('required=""');
    expect(html).toContain('type="button"');
  });
  it("renders feedback and native interactive semantics", () => {
    const html = renderToStaticMarkup(
      <>
        <Alert tone="danger">Problem</Alert>
        <Toast>Saved</Toast>
        <Skeleton label="Loading tags" />
        <Dropdown label="Actions">
          <a href="/">Home</a>
        </Dropdown>
        <Dialog open={false} title="Details" onClose={() => {}}>
          Content
        </Dialog>
      </>,
    );
    expect(html).toContain('role="alert"');
    expect(html).toContain('role="status"');
    expect(html).toContain('aria-label="Loading tags"');
    expect(html).toContain("<summary>Actions</summary>");
    expect(html).toContain("<dialog");
    expect(html).toContain("aria-labelledby=");
  });
});
