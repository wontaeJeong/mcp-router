import { z } from "zod";

import type { RewriteRuleWrite } from "./api";

const pointerPattern = /^\/(?:[^~/]|~[01])+(?:\/(?:[^~/]|~[01])*)*$/;
const pointerSchema = z.string().regex(pointerPattern, {
  error: "Use a valid non-root RFC 6901 path.",
});
const operationSchema = z.discriminatedUnion("op", [
  z.object({ op: z.literal("set"), path: pointerSchema, value: z.unknown() }),
  z.object({ op: z.literal("delete"), path: pointerSchema }),
  z.object({
    op: z.literal("replace_body"),
    path: z.literal(""),
    value: z.union([
      z.record(z.string(), z.unknown()),
      z.string().regex(/^\$\{[^{}]+\}$/),
    ]),
  }),
]);

const ruleSchema = z
  .object({
    name: z.string().trim().min(1, "Name must not be blank").max(200),
    enabled: z.boolean(),
    priority: z
      .number()
      .int("Priority must be an integer")
      .min(0, "Priority must be between 0 and 1000000")
      .max(1_000_000, "Priority must be between 0 and 1000000"),
    match: z.object({
      method: z.string().max(200).nullable().default(null),
      name: z.string().max(200).nullable().default(null),
    }),
    operations: z.array(operationSchema).min(1),
    version: z.number().int().min(0),
  })
  .superRefine((rule, context) => {
    const replacementCount = rule.operations.filter(
      (operation) => operation.op === "replace_body",
    ).length;
    if (replacementCount > 0 && rule.operations.length !== 1) {
      context.addIssue({
        code: "custom",
        message: "replace_body must be the sole operation.",
        path: ["operations"],
      });
      return;
    }
    const deletedPaths: Array<readonly string[]> = [];
    for (const [index, operation] of rule.operations.entries()) {
      if (operation.op === "replace_body") continue;
      const path = decodePointer(operation.path);
      if (deletedPaths.some((deleted) => isDescendant(path, deleted))) {
        context.addIssue({
          code: "custom",
          message:
            "An operation cannot target a descendant of an earlier delete.",
          path: ["operations", index, "path"],
        });
        return;
      }
      if (operation.op === "delete") deletedPaths.push(path);
    }
  });

function decodePointer(pointer: string): readonly string[] {
  return pointer
    .slice(1)
    .split("/")
    .map((token) => token.replaceAll("~1", "/").replaceAll("~0", "~"));
}

function isDescendant(
  path: readonly string[],
  ancestor: readonly string[],
): boolean {
  return (
    path.length > ancestor.length &&
    ancestor.every((token, index) => path[index] === token)
  );
}

export function validateRuleWrite(input: RewriteRuleWrite) {
  return ruleSchema.safeParse(input);
}
