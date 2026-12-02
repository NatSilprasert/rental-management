/** A card with a title, one line and an optional action, for lists with nothing in them. */
export function EmptyState({ title, text, action }: { title: string; text: string; action?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-1 rounded-xl border bg-card px-4 py-8 text-center sm:px-5">
      <p className="text-xl font-semibold">{title}</p>
      <p className="text-base text-muted-foreground">{text}</p>
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}
