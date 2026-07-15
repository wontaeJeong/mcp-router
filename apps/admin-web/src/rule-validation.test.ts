import { describe, expect, it } from "vitest";

import type { RewriteOperation, RewriteRuleWrite } from "./api";
import { validateRuleWrite } from "./rule-validation";

const set = (path: string): RewriteOperation => ({
  op: "set",
  path,
  value: "value",
});
const remove = (path: string): RewriteOperation => ({ op: "delete", path });
const replace = (): RewriteOperation => ({
  op: "replace_body",
  path: "",
  value: { jsonrpc: "2.0" },
});
const rule = (
  operations: readonly RewriteOperation[],
  overrides: Partial<RewriteRuleWrite> = {},
): RewriteRuleWrite => ({
  name: "Identity context",
  enabled: true,
  priority: 100,
  match: { method: null, name: null },
  operations,
  version: 0,
  ...overrides,
});

describe("validateRuleWrite", () => {
  it.each([
    ["one set", [set("/params/name")]],
    ["one delete", [remove("/params/name")]],
    ["sole replacement", [replace()]],
    ["repeated set", [set("/params/name"), set("/params/name")]],
    ["delete after descendant", [set("/a/b"), remove("/a")]],
    ["escaped siblings", [remove("/a~1b"), set("/a/b")]],
    ["array siblings", [remove("/items/0"), set("/items/1/name")]],
  ])("accepts the decision-table row %s", (_name, operations) => {
    const result = validateRuleWrite(rule(operations));

    expect(result.success).toBe(true);
  });

  it("accepts delete then set on the identical path", () => {
    const result = validateRuleWrite(rule([remove("/a"), set("/a")]));

    expect(result.success).toBe(true);
  });

  it("accepts set on an ancestor then set on its descendant", () => {
    const result = validateRuleWrite(rule([set("/a"), set("/a/b")]));

    expect(result.success).toBe(true);
  });

  it.each([
    ["set then replacement", [set("/params/name"), replace()]],
    ["replacement then delete", [replace(), remove("/params/name")]],
    ["multiple replacements", [replace(), replace()]],
    ["delete then descendant set", [remove("/a"), set("/a/b")]],
    ["delete then descendant delete", [remove("/a"), remove("/a/b")]],
    ["decoded escaped ancestor", [remove("/a~1b"), set("/a~1b/c")]],
    ["array ancestor", [remove("/items/0"), set("/items/0/name")]],
  ])("rejects the decision-table row %s", (_name, operations) => {
    const result = validateRuleWrite(rule(operations));

    expect(result.success).toBe(false);
  });

  it.each([
    0, 1_000_000,
  ])("accepts inclusive priority boundary %i", (priority) => {
    expect(validateRuleWrite(rule([set("/a")], { priority })).success).toBe(
      true,
    );
  });

  it.each([
    -1,
    1_000_001,
    1.5,
    Number.NaN,
  ])("rejects malformed priority %s", (priority) => {
    expect(validateRuleWrite(rule([set("/a")], { priority })).success).toBe(
      false,
    );
  });

  it("trims a non-empty rule name", () => {
    const result = validateRuleWrite(rule([set("/a")], { name: "  Tenant  " }));

    expect(result).toMatchObject({ success: true, data: { name: "Tenant" } });
  });

  it.each(["", "   "])("rejects empty trimmed name %j", (name) => {
    expect(validateRuleWrite(rule([set("/a")], { name })).success).toBe(false);
  });

  it.each([
    "",
    "a",
    "/a~",
    "/a~2b",
  ])("rejects malformed non-root pointer %j", (path) => {
    expect(validateRuleWrite(rule([set(path)])).success).toBe(false);
  });
});
