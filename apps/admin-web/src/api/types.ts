import type { components } from "./generated";

export type AdminIdentity = components["schemas"]["AdminIdentity"];
export type Route = components["schemas"]["Route"];
export type RouteWrite = components["schemas"]["RouteWrite"];
export type RouteUpdateWrite = components["schemas"]["RouteUpdateWrite"];
export type RoutePage = components["schemas"]["RoutePage"];
export type RewriteRule = components["schemas"]["RewriteRule"];
export type RewriteRuleWrite = components["schemas"]["RewriteRuleWrite"];
export type RewriteOperation = components["schemas"]["RewriteOperation"];
export type RewritePreviewRequest =
  components["schemas"]["RewritePreviewRequest"];
export type RewritePreviewResult =
  components["schemas"]["RewritePreviewResult"];
export type RewriteContextSchema =
  components["schemas"]["RewriteContextSchema"];
export type RewriteContextSchemaEntry =
  components["schemas"]["RewriteContextSchemaEntry"];
export type AuditEvent = components["schemas"]["AuditEvent"];
export type AuditEventPage = components["schemas"]["AuditEventPage"];
export type ConnectionTestResult =
  components["schemas"]["ConnectionTestResult"];

export type RouteListFilter = {
  readonly cursor?: string;
  readonly enabled?: boolean;
};
export type AuditFilter = {
  readonly cursor?: string;
  readonly action?: string;
};

export interface AdminApi {
  getIdentity(): Promise<AdminIdentity>;
  logout(csrfToken: string): Promise<void>;
  listRoutes(filter: RouteListFilter): Promise<RoutePage>;
  getRoute(id: string): Promise<Route>;
  createRoute(input: RouteWrite, csrfToken: string): Promise<Route>;
  updateRoute(
    id: string,
    input: RouteUpdateWrite,
    csrfToken: string,
  ): Promise<Route>;
  deleteRoute(id: string, version: number, csrfToken: string): Promise<void>;
  testConnection(id: string, csrfToken: string): Promise<ConnectionTestResult>;
  getRewriteContextSchema(): Promise<RewriteContextSchema>;
  listRules(id: string): Promise<readonly RewriteRule[]>;
  createRule(
    id: string,
    input: RewriteRuleWrite,
    csrfToken: string,
  ): Promise<RewriteRule>;
  updateRule(
    id: string,
    ruleId: string,
    input: RewriteRuleWrite,
    csrfToken: string,
  ): Promise<RewriteRule>;
  deleteRule(
    id: string,
    ruleId: string,
    version: number,
    csrfToken: string,
  ): Promise<void>;
  preview(
    id: string,
    input: RewritePreviewRequest,
    csrfToken: string,
  ): Promise<RewritePreviewResult>;
  listAuditEvents(filter: AuditFilter): Promise<AuditEventPage>;
}

export class ApiError extends Error {
  readonly name = "ApiError";
  constructor(
    readonly status: number,
    readonly title: string,
    readonly requestId?: string,
  ) {
    super(title);
  }
}
