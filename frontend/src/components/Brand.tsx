import { Link } from "@/i18n/navigation";
import { cn } from "@/lib/utils";

/** The Rentique wordmark. Pass `href` to make it a home link. */
export function Brand({ href, className }: { href?: string; className?: string }) {
  const classes = cn("text-2xl font-bold tracking-tight text-primary", className);
  if (!href) return <span className={classes}>Rentique</span>;
  return (
    <Link href={href} className={classes}>
      Rentique
    </Link>
  );
}
