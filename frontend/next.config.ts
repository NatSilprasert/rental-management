import type { NextConfig } from "next";

// Go backend origin. Browser calls go to /api/* on this Next.js origin and are
// proxied here, which keeps the session cookie first-party (no CORS).
// Note: rewrites are resolved at build time, so set API_URL when building.
const API_URL = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  output: "standalone",
  cacheComponents: true,
  partialPrefetching: true,
  experimental: {
    // Only validate instant navigation on segments that opt in with
    // `export const instant = true`. The signed-in app loads its data on the
    // client, so blanket validation would only produce noise.
    instantInsights: { validationLevel: "manual-warning" },
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async rewrites() {
    return [
      { source: "/api/:path*", destination: `${API_URL}/api/:path*` },
      { source: "/healthz", destination: `${API_URL}/healthz` },
    ];
  },
};

export default nextConfig;
