export function InviteHeading({ title, description }: { title: string; description: string }) {
  return (
    <div className="flex flex-col gap-2">
      <h1 className="text-2xl font-semibold break-words">{title}</h1>
      <p className="text-base text-muted-foreground">{description}</p>
    </div>
  );
}
