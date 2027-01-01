export { client } from "./gen/client.gen";
export * from "./gen/index";
export * from "./gen/zod.gen";
export * from "./gen/@tanstack/react-query.gen";
export {
  type ApiClientOptions,
  configureApiClient,
  parseProblemDetails,
  type ProblemDetailError,
  type ProblemDetails,
  withRequestHeaders,
} from "./http";
