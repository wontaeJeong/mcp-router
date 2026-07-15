import ky, { HTTPError } from "ky";
import { z } from "zod";

import type {
  AdminApi,
  AdminIdentity,
  AuditEventPage,
  AuditFilter,
  ConnectionTestResult,
  RewriteContextSchema,
  RewritePreviewRequest,
  RewritePreviewResult,
  RewriteRule,
  Route,
  RouteListFilter,
  RoutePage,
} from "./types";
import { ApiError } from "./types";

const problemSchema = z.object({
  title: z.string(),
  status: z.number(),
  requestId: z.string().optional(),
});
const apiBaseUrl = import.meta.env.VITE_API_BASE_URL;
const client = ky.create({
  baseUrl:
    apiBaseUrl === undefined || apiBaseUrl === ""
      ? new URL("/", window.location.href).href
      : apiBaseUrl,
  credentials: "include",
  retry: 0,
  timeout: 15_000,
});

async function request<T>(request: Promise<T>): Promise<T> {
  try {
    return await request;
  } catch (error) {
    if (error instanceof HTTPError) {
      const problem = problemSchema.safeParse(error.data);
      if (problem.success)
        throw new ApiError(
          problem.data.status,
          problem.data.title,
          problem.data.requestId,
        );
      throw new ApiError(error.response.status, "Admin API request failed");
    }
    throw error;
  }
}

const mutation = (csrfToken: string) => ({
  headers: { "X-CSRF-Token": csrfToken },
});
const query = (
  value: Record<string, string | number | boolean | undefined>,
) => ({ searchParams: value });
const segment = (value: string): string => encodeURIComponent(value);

export const httpAdminApi: AdminApi = {
  getIdentity: () => request(client.get("api/v1/me").json<AdminIdentity>()),
  logout: (csrfToken) =>
    request(
      client.post("api/v1/logout", mutation(csrfToken)).then(() => undefined),
    ),
  listRoutes: (filter: RouteListFilter) =>
    request(
      client
        .get("api/v1/mcps", query({ ...filter, limit: 50 }))
        .json<RoutePage>(),
    ),
  getRoute: (id) =>
    request(client.get(`api/v1/mcps/${segment(id)}`).json<Route>()),
  createRoute: (input, csrfToken) =>
    request(
      client
        .post("api/v1/mcps", { ...mutation(csrfToken), json: input })
        .json<Route>(),
    ),
  updateRoute: (id, input, csrfToken) =>
    request(
      client
        .put(`api/v1/mcps/${segment(id)}`, {
          ...mutation(csrfToken),
          json: input,
        })
        .json<Route>(),
    ),
  deleteRoute: (id, version, csrfToken) =>
    request(
      client
        .delete(`api/v1/mcps/${segment(id)}`, {
          ...mutation(csrfToken),
          searchParams: { version },
        })
        .then(() => undefined),
    ),
  testConnection: (id, csrfToken) =>
    request(
      client
        .post(`api/v1/mcps/${segment(id)}/connection-test`, mutation(csrfToken))
        .json<ConnectionTestResult>(),
    ),
  getRewriteContextSchema: () =>
    request(
      client.get("api/v1/rewrite-context-schema").json<RewriteContextSchema>(),
    ),
  listRules: (id) =>
    request(
      client
        .get(`api/v1/mcps/${segment(id)}/rewrite-rules`)
        .json<readonly RewriteRule[]>(),
    ),
  createRule: (id, input, csrfToken) =>
    request(
      client
        .post(`api/v1/mcps/${segment(id)}/rewrite-rules`, {
          ...mutation(csrfToken),
          json: input,
        })
        .json<RewriteRule>(),
    ),
  updateRule: (id, ruleId, input, csrfToken) =>
    request(
      client
        .put(`api/v1/mcps/${segment(id)}/rewrite-rules/${segment(ruleId)}`, {
          ...mutation(csrfToken),
          json: input,
        })
        .json<RewriteRule>(),
    ),
  deleteRule: (id, ruleId, version, csrfToken) =>
    request(
      client
        .delete(`api/v1/mcps/${segment(id)}/rewrite-rules/${segment(ruleId)}`, {
          ...mutation(csrfToken),
          searchParams: { version },
        })
        .then(() => undefined),
    ),
  preview: (id, input: RewritePreviewRequest, csrfToken) =>
    request(
      client
        .post(`api/v1/mcps/${segment(id)}/rewrite-preview`, {
          ...mutation(csrfToken),
          json: input,
        })
        .json<RewritePreviewResult>(),
    ),
  listAuditEvents: (filter: AuditFilter) =>
    request(
      client
        .get("api/v1/audit-events", query({ ...filter, limit: 50 }))
        .json<AuditEventPage>(),
    ),
};
