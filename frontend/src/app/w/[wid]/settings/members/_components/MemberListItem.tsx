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
    <li className="flex items-center gap-3 py-3 sm:gap-4 sm:py-4">
      <Avatar className="size-9 sm:size-11">
        <AvatarImage src={avatarUrl || undefined} alt="" />
        <AvatarFallback>{initials(name)}</AvatarFallback>
      </Avatar>
      <div className="min-w-0 flex-1">
        {/* One line: a long name is cut short, badges stay whole. */}
        <div className="flex items-center gap-1.5 sm:gap-3">
          <p className="min-w-0 truncate text-base">{name}</p>
          {badges}
        </div>
        <p className="truncate text-sm text-muted-foreground">{email}</p>
      </div>
      {actions}
    </li>
  );
}
