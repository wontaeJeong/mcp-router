import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";

import { App, applicationTitle } from "./app";

describe("App", () => {
  it("renders the bootstrap status", () => {
    const markup = renderToStaticMarkup(<App />);

    expect(markup).toContain(applicationTitle);
    expect(markup).toContain("architecture contracts are ready");
  });
});
