import {
  type LoginInputBodyWritable,
  type LoginResult,
  login,
  parseProblemDetails,
  zLoginInputBodyWritable,
} from "@korsa-erp/api-client";
import { createServerFn } from "@tanstack/react-start";
import type { SerializableProblem } from "#/components/feedback/problem-alert";

export type LoginActionResult = { ok: true; data: LoginResult } | { ok: false; problem: SerializableProblem };

function getApiBaseUrl(): string {
  return process.env.API_INTERNAL_URL || process.env.SERVER_URL || "http://localhost:8080";
}

function toSafeProblem(
  error: unknown,
  fallbackStatus: number,
  fallbackTitle: string,
  fallbackDetail: string,
): SerializableProblem {
  const parsed = parseProblemDetails(error);
  if (parsed) {
    const errors = parsed.errors
      ?.filter((item) => typeof item.message === "string" && item.message.length > 0)
      .map((item) => ({
        location: typeof item.location === "string" ? item.location : undefined,
        message: item.message,
      }));

    return {
      type: parsed.type,
      title: parsed.title ?? fallbackTitle,
      status: parsed.status ?? fallbackStatus,
      detail: parsed.detail ?? fallbackDetail,
      instance: parsed.instance,
      errors: errors && errors.length > 0 ? errors : undefined,
    };
  }

  return {
    status: fallbackStatus,
    title: fallbackTitle,
    detail: fallbackDetail,
  };
}

export const loginFn = createServerFn({ method: "POST" })
  .validator((input: LoginInputBodyWritable) => zLoginInputBodyWritable.parse(input))
  .handler(async ({ data }): Promise<LoginActionResult> => {
    const baseURL = getApiBaseUrl();
    try {
      const response = await login({
        baseURL,
        body: data,
        throwOnError: false,
      });

      if (response.error !== undefined || !response.data) {
        const status = response.status ?? 401;
        return {
          ok: false,
          problem: toSafeProblem(
            response.error ?? response,
            status,
            status === 401 ? "Kredensial Tidak Valid" : status === 422 ? "Validasi Gagal" : "Gagal Masuk",
            status === 401 ? "Email atau kata sandi salah." : "Permintaan login tidak dapat diproses.",
          ),
        };
      }

      return {
        ok: true,
        data: response.data,
      };
    } catch (error) {
      return {
        ok: false,
        problem: toSafeProblem(
          error,
          503,
          "Server API Tidak Dapat Dihubungi",
          `Pastikan backend API berjalan di ${baseURL} lalu coba lagi.`,
        ),
      };
    }
  });
