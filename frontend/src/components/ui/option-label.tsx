/** A dropdown option with an optional second line explaining it. */
export function OptionLabel({ label, description }: { label: string; description?: string }) {
  return (
    <span className="flex min-w-0 flex-col">
      <span>{label}</span>
      {description && <span className="text-xs text-muted-foreground">{description}</span>}
    </span>
  );
}
