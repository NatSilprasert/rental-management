"use client";

import { useQueryClient } from "@tanstack/react-query";
import { MoreHorizontalIcon, PencilIcon, Trash2Icon } from "lucide-react";
import { useState } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Switch } from "@/components/ui/switch";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useDeleteChatbotIntent, useUpdateChatbotIntent } from "@/lib/api/generated/chatbot/chatbot";
import type { Intent } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { cn } from "@/lib/utils";
import { invalidateReplies, replyFields } from "./replies";

/** A question guideline can run long, so a name for it is its start. */
const short = (text: string) => (text.length > 40 ? `${text.slice(0, 40)}…` : text);

/** One row per custom reply; the row opens it, the switch turns it on or off. */
export function ReplyList({ replies, onOpen }: { replies: Intent[]; onOpen: (reply: Intent) => void }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const manage = can("chatbot:manage");
  // Kept after the dialog closes, so its text doesn't vanish while it fades.
  const [deleting, setDeleting] = useState<Intent | null>(null);
  const [confirming, setConfirming] = useState(false);

  const failed = (e: unknown) => toast.error(errorMessage(e));
  const update = useUpdateChatbotIntent({
    mutation: { onSuccess: () => invalidateReplies(queryClient, workspace.id), onError: failed },
  });
  const remove = useDeleteChatbotIntent({
    mutation: {
      onSuccess: () => {
        toast.success(t.chatbot.replyDeleted);
        invalidateReplies(queryClient, workspace.id);
        setConfirming(false);
      },
      onError: failed,
    },
  });

  return (
    <>
      <ul className="rounded-xl border bg-card px-4 sm:px-5">
        {replies.map((reply) => (
          <li key={reply.id} className="relative flex items-center gap-3 border-b py-3 last:border-0">
            <div className={cn("min-w-0 flex-1", !reply.active && "opacity-60")}>
              <button
                type="button"
                onClick={() => onOpen(reply)}
                className="block max-w-full text-left font-semibold outline-none line-clamp-2 after:absolute after:-inset-x-2 after:inset-y-0 after:rounded-lg focus-visible:after:ring-3 focus-visible:after:ring-ring/50 focus-visible:after:ring-inset"
              >
                {reply.question}
              </button>
              <p className="truncate text-xs text-muted-foreground">{reply.replyText}</p>
            </div>
            {/* Above the row's button, so these take their own clicks. */}
            <div className="relative z-10 flex items-center gap-2">
              <Switch
                aria-label={t.chatbot.toggle(short(reply.question))}
                checked={reply.active}
                disabled={!manage || update.isPending}
                onCheckedChange={(active) =>
                  update.mutate({ wid: workspace.id, iid: reply.id, data: { ...replyFields(reply), active } })
                }
              />
              {manage && (
                <DropdownMenu>
                  <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label={`${t.rooms.more}: ${short(reply.question)}`} />}>
                    <MoreHorizontalIcon />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem onClick={() => onOpen(reply)}>
                      <PencilIcon />
                      {t.chatbot.edit}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      variant="destructive"
                      onClick={() => {
                        setDeleting(reply);
                        setConfirming(true);
                      }}
                    >
                      <Trash2Icon />
                      {t.chatbot.delete}
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              )}
            </div>
          </li>
        ))}
      </ul>

      <AlertDialog open={confirming} onOpenChange={setConfirming}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t.chatbot.deleteTitle(short(deleting?.question ?? ""))}</AlertDialogTitle>
            <AlertDialogDescription>{t.chatbot.deleteText}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={remove.isPending}
              onClick={() => deleting && remove.mutate({ wid: workspace.id, iid: deleting.id })}
            >
              {t.chatbot.delete}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
