import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

/** One setting: what it is on the left, its value or control on the right (stacked on small screens). */
export function SettingRow({
  title,
  description,
  htmlFor,
  children,
  className,
}: {
  title: string;
  description: string;
  /** The id of the control, when the row holds a form field. */
  htmlFor?: string;
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("grid gap-3 py-4 sm:py-5 sm:grid-cols-[minmax(0,1fr)_minmax(0,26rem)] sm:items-center sm:gap-8", className)}>
      <div className="flex flex-col gap-1">
        {htmlFor ? <Label htmlFor={htmlFor}>{title}</Label> : <p className="text-base leading-none font-semibold">{title}</p>}
        <p className="text-sm text-muted-foreground">{description}</p>
      </div>
      <div className="min-w-0">{children}</div>
    </div>
  );
}
