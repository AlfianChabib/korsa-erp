import { isAxiosError } from "axios";
import { client } from "./gen/client.gen";

export interface ProblemDetailError {
  location?: string;
  message: string;
  value?: unknown;
}

export interface ProblemDetails {
  $schema?: string;
  type?: string;
  title?: string;
  status?: number;
  detail?: string;
  instance?: string;
  errors?: ProblemDetailError[];
  [key: string]: unknown;
}

export interface ApiClientOptions {
  baseURL: string;
  withCredentials?: boolean;
}

/**
 * Configures the shared Axios client for browser or server usage.
 * Never store per-user `cookie` headers on this shared instance in SSR.
 */
export function configureApiClient(options: ApiClientOptions): void {
  client.setConfig({
    baseURL: options.baseURL,
    withCredentials: options.withCredentials ?? true,
  });
}

/**
 * Returns a per-request header option object for SSR-safe calls
 * (e.g. forwarding `cookie` inside TanStack Start `createServerFn`).
 */
export function withRequestHeaders(
  headers: Record<string, string | undefined>,
): { headers: Record<string, string> } {
  const clean: Record<string, string> = {};
  for (const [key, value] of Object.entries(headers)) {
    if (value !== undefined && value !== "") {
      clean[key] = value;
    }
  }
  return { headers: clean };
}

/**
 * Extracts an RFC 9457 Problem Details object from an Axios error or raw payload.
 */
export function parseProblemDetails(error: unknown): ProblemDetails | null {
  const payload = isAxiosError(error) ? error.response?.data : error;
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
    return null;
  }

  const record = payload as Record<string, unknown>;
  const hasProblemField =
    typeof record.title === "string" ||
    typeof record.detail === "string" ||
    typeof record.status === "number" ||
    typeof record.type === "string";

  if (!hasProblemField) {
    return null;
  }

  return record as ProblemDetails;
}
