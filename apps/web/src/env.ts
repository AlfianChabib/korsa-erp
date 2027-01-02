import { createEnv } from "@t3-oss/env-core";
import { z } from "zod";

const isServer = typeof window === "undefined";

export const env = createEnv({
  isServer,

  server: {
    API_INTERNAL_URL: z.url().optional(),
    SERVER_URL: z.url().optional(),
    APP_ORIGIN: z.url().optional(),
    COOKIE_SECURE: z.stringbool().optional(),
  },

  /**
   * The prefix that client-side variables must have. This is enforced both at
   * a type-level and at runtime.
   */
  clientPrefix: "VITE_",

  client: {
    VITE_APP_TITLE: z.string().min(1).optional(),
  },

  /**
   * On the server (Nitro / Bun runtime), merge `process.env` over `import.meta.env`
   * so server-only variables work in both Vite dev and production server builds
   * without leaking them into browser bundles.
   */
  runtimeEnv: isServer && typeof process !== "undefined" ? { ...import.meta.env, ...process.env } : import.meta.env,

  /**
   * Treat empty strings (e.g. `VAR=` in a `.env` file) as undefined so optional
   * schemas and defaults behave predictably.
   */
  emptyStringAsUndefined: true,
});
