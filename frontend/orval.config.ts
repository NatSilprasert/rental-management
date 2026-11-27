import { defineConfig } from "orval";

// Generates typed fetchers + TanStack Query hooks from the Go backend's
// swagger spec. Regenerate with `yarn api:gen` (or `make gen` at repo root).
export default defineConfig({
  api: {
    input: "../backend/docs/swagger.json",
    output: {
      target: "src/lib/api/generated/endpoints.ts",
      schemas: "src/lib/api/generated/model",
      mode: "tags-split",
      client: "react-query",
      httpClient: "fetch",
      clean: true,
      override: {
        mutator: { path: "src/lib/api/fetcher.ts", name: "apiFetch" },
        // The fetcher throws ApiError on non-2xx, so hooks return the body directly.
        fetch: { includeHttpResponseReturnType: false },
      },
    },
  },
});
