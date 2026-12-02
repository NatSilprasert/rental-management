"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useCreateChatbotIntent, useUpdateChatbotIntent } from "@/lib/api/generated/chatbot/chatbot";
import type { Intent, IntentRequest } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { Bubble } from "./ReplyView";
import { BLANK_REPLY, fillNames, invalidateReplies, replyFields } from "./replies";

const PLACEHOLDERS = ["{name}", "{business}"];

/** Adds a custom reply, or edits `reply`. Read-only for those who can't manage the chatbot. */
export function ReplyDialog({
  open,
  onOpenChange,
  reply,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  reply: Intent | null;
}) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const [form, setForm] = useState<IntentRequest>(BLANK_REPLY);
  // Kept as typed, so a new line can be started.
  const [examples, setExamples] = useState("");
  const [showInvalid, setShowInvalid] = useState(false);
  const [wasOpen, setWasOpen] = useState(false);
  const readOnly = !can("chatbot:manage");
  const f = t.chatbot.fields;

  // Start from the reply each time the dialog opens.
  if (open !== wasOpen) {
    setWasOpen(open);
    if (open) {
      setForm(reply ? replyFields(reply) : BLANK_REPLY);
      setExamples(reply?.examples.join("\n") ?? "");
      setShowInvalid(false);
    }
  }

  const done = (message: string) => () => {
    toast.success(message);
    invalidateReplies(queryClient, workspace.id);
    onOpenChange(false);
  };
  const failed = (e: unknown) => toast.error(errorMessage(e));
  const create = useCreateChatbotIntent({ mutation: { onSuccess: done(t.chatbot.replyAdded), onError: failed } });
  const update = useUpdateChatbotIntent({ mutation: { onSuccess: done(t.chatbot.replySaved), onError: failed } });
  const busy = create.isPending || update.isPending;

  const set = (change: Partial<IntentRequest>) => setForm((prev) => ({ ...prev, ...change }));
  const lines = examples.split("\n").map((e) => e.trim()).filter(Boolean);
  const invalid = { name: !form.name.trim(), examples: lines.length === 0, replyText: !form.replyText.trim() };

  const submit = () => {
    if (readOnly) return;
    if (Object.values(invalid).some(Boolean)) {
      setShowInvalid(true);
      return;
    }
    const data = { ...form, examples: lines };
    if (reply) update.mutate({ wid: workspace.id, iid: reply.id, data });
    else create.mutate({ wid: workspace.id, data });
  };

  return (
    <Dialog open={open} onOpenChange={(next) => !busy && onOpenChange(next)}>
      <DialogContent className="flex max-h-[calc(100dvh-2rem)] flex-col gap-0 p-0 sm:max-w-xl sm:p-0">
        <form
          noValidate
          className="flex min-h-0 flex-col"
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
        >
          <DialogHeader className="border-b px-4 py-3 sm:px-5">
            <DialogTitle>{reply ? t.chatbot.editTitle : t.chatbot.newTitle}</DialogTitle>
            <DialogDescription>{t.chatbot.replyHint}</DialogDescription>
          </DialogHeader>

          <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-4 sm:px-5">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="reply-name">{f.name}</Label>
              <Input
                id="reply-name"
                maxLength={60}
                placeholder={f.namePlaceholder}
                value={form.name}
                disabled={readOnly}
                aria-invalid={showInvalid && invalid.name}
                onChange={(e) => set({ name: e.target.value })}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="reply-examples">{f.examples}</Label>
              <Textarea
                id="reply-examples"
                placeholder={f.examplesPlaceholder}
                value={examples}
                disabled={readOnly}
                aria-invalid={showInvalid && invalid.examples}
                onChange={(e) => setExamples(e.target.value)}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="reply-text">{f.reply}</Label>
              <Textarea
                id="reply-text"
                maxLength={2000}
                value={form.replyText}
                disabled={readOnly}
                aria-invalid={showInvalid && invalid.replyText}
                onChange={(e) => set({ replyText: e.target.value })}
              />
              {!readOnly && (
                <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  {f.insert}
                  {PLACEHOLDERS.map((p) => (
                    <Button key={p} type="button" variant="outline" size="xs" onClick={() => set({ replyText: form.replyText + p })}>
                      {p === "{name}" ? f.contactName : f.businessName}
                    </Button>
                  ))}
                </div>
              )}
            </div>

            {form.replyText.trim() && (
              <div className="flex flex-col gap-2 rounded-lg bg-muted/50 p-3">
                <p className="text-xs text-muted-foreground">{f.preview}</p>
                <Bubble from="bot">{fillNames(form.replyText, workspace.name)}</Bubble>
              </div>
            )}

            <label className="flex items-center justify-between gap-3">
              <span>
                <span className="block text-base font-semibold">{f.active}</span>
                <span className="block text-xs text-muted-foreground">{f.activeHint}</span>
              </span>
              <Switch checked={form.active} disabled={readOnly} onCheckedChange={(active) => set({ active })} />
            </label>
          </div>

          <DialogFooter className="mx-0 mb-0 sm:mx-0 sm:mb-0">
            <Button type="button" variant="ghost" disabled={busy} onClick={() => onOpenChange(false)}>
              {readOnly ? t.common.close : t.common.cancel}
            </Button>
            {!readOnly && (
              <Button type="submit" disabled={busy}>
                {busy ? t.chatbot.saving : t.chatbot.save}
              </Button>
            )}
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
