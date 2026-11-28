/**
 * A full-screen flow outside the workspace (onboarding, invitations): the
 * content sits in the true middle, with a soft wash behind the top.
 */
export function CenteredScreen({
  header,
  footer,
  children,
}: {
  header?: React.ReactNode;
  footer?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    // Equal rows above and below keep the content centred on the screen,
    // whatever sits at the top and bottom of them.
    <main className="relative isolate grid flex-1 grid-cols-1 grid-rows-[1fr_auto_1fr] justify-items-center gap-6 bg-card px-4 py-6">
      <div aria-hidden className="absolute inset-x-0 top-0 -z-10 h-80 bg-linear-to-r from-secondary via-card to-secondary">
        <div className="size-full bg-linear-to-t from-card to-transparent" />
      </div>
      <div className="row-start-1 self-start">{header}</div>
      <div className="row-start-2 flex w-full flex-col items-center">{children}</div>
      <div className="row-start-3 self-end">{footer}</div>
    </main>
  );
}
