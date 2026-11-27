import { ApiError } from "@/lib/api/fetcher";

export function errorMessage(error: unknown, fallback = "Something went wrong. Please try again."): string {
  if (error instanceof ApiError) {
    if (error.fields?.length) {
      return `${error.message}: ${error.fields.map((f) => f.field).join(", ")}`;
    }
    return error.message;
  }
  return fallback;
}
