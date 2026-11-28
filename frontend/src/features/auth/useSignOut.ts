import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "@/i18n/navigation";
import { useLogout } from "@/lib/api/generated/auth/auth";

/** Ends the session, drops cached data and goes to the sign-in page. */
export function useSignOut(returnTo?: string) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const logout = useLogout({
    mutation: {
      onSettled: () => {
        queryClient.clear();
        router.replace(returnTo ? `/login?redirect=${encodeURIComponent(returnTo)}` : "/login");
      },
    },
  });
  return () => logout.mutate();
}
