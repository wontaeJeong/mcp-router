import { httpAdminApi } from "./client";
import type { AdminApi } from "./types";

export const adminApi: AdminApi =
  import.meta.env.DEV && import.meta.env.VITE_USE_MOCK_API === "true"
    ? (await import("./mock")).mockAdminApi
    : httpAdminApi;
export * from "./types";
