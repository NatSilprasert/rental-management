import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { initials } from "@/features/auth/UserMenu";

/** One row of the members list: avatar, name with status badges, email, actions. */
export function MemberListItem({
  name,
  email,
  avatarUrl,
  badges,
  actions,
}: {
  name: string;
  email: string;
  avatarUrl?: string;
  badges: React.ReactNode;
  actions: React.ReactNode;
}) {
  return (
    <li className="flex items-center gap-4 py-4">
      <Avatar className="size-11">
        <AvatarImage src={avatarUrl || undefined} alt="" />
        <AvatarFallback>{initials(name)}</AvatarFallback>
      </Avatar>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <p className="max-w-full truncate text-base">{name}</p>
          {badges}
        </div>
        <p className="truncate text-sm text-muted-foreground">{email}</p>
      </div>
      {actions}
    </li>
  );
}
