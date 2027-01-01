import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "../../contracts/openapi.yaml",
  output: "./src/gen",
  plugins: [
    "@hey-api/client-axios",
    "@hey-api/typescript",
    "@hey-api/sdk",
    "zod",
    {
      name: "@tanstack/react-query",
      mutationOptions: true,
    },
  ],
});
