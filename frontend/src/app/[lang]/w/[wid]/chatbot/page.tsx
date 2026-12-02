"use client";

import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ReplyDialog } from "@/features/chatbot/ReplyDialog";
import { ReplyList } from "@/features/chatbot/ReplyList";
import { SettingsCard } from "@/features/chatbot/SettingsCard";
import { TestPanel } from "@/features/chatbot/TestPanel";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useGetChatbotSettings, useListChatbotIntents } from "@/lib/api/generated/chatbot/chatbot";
import type { Intent } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";

export default function ChatbotPage() {
  const { locale, t } = useI18n();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const manage = can("chatbot:manage");
  const { data: replies, error: repliesError } = useListChatbotIntents(workspace.id);
  const { data: settings, error: settingsError } = useGetChatbotSettings(workspace.id);
  const bot = settings?.personalities.find((p) => p.key === settings.personality);
  const botName = (locale === "th" ? bot?.thaiName : bot?.name) ?? "";
  // Kept after the dialog closes, so it doesn't change while it fades.
  const [editing, setEditing] = useState<Intent | null>(null);
  const [dialogOpen, setDialogOpen] = useState(false);

  const openReply = (reply: Intent | null) => {
    setEditing(reply);
    setDialogOpen(true);
  };
  const error = repliesError ?? settingsError;

  return (
    <div className="flex flex-col gap-4">
      <div>
        <h1 className="text-2xl font-semibold">{t.chatbot.title}</h1>
        <p className="text-base text-muted-foreground">{t.chatbot.subtitle}</p>
      </div>

      {error ? (
        <p className="text-sm text-destructive">{errorMessage(error)}</p>
      ) : !replies || !settings ? (
        <Skeleton className="h-64 rounded-xl" />
      ) : (
        <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_24rem]">
          <div className="flex min-w-0 flex-col gap-5">
            <section className="flex flex-col gap-3">
              <div className="flex items-end justify-between gap-3">
                <div>
                  <h2 className="text-xl font-semibold">{t.chatbot.customTitle}</h2>
                  <p className="text-base text-muted-foreground">{t.chatbot.customText}</p>
                </div>
                {manage && replies.length > 0 && (
                  <Button variant="outline" onClick={() => openReply(null)}>
                    <PlusIcon />
                    {t.chatbot.add}
                  </Button>
                )}
              </div>
              {replies.length ? (
                <ReplyList replies={replies} onOpen={openReply} />
              ) : (
                <EmptyState
                  title={t.chatbot.emptyTitle}
                  text={t.chatbot.emptyText}
                  action={
                    manage && (
                      <Button variant="outline" onClick={() => openReply(null)}>
                        <PlusIcon />
                        {t.chatbot.add}
                      </Button>
                    )
                  }
                />
              )}
            </section>
            <section className="flex flex-col gap-3">
              <div>
                <h2 className="text-xl font-semibold">{t.chatbot.settings.title}</h2>
                <p className="text-base text-muted-foreground">{t.chatbot.settings.text}</p>
              </div>
              <SettingsCard key={workspace.id} settings={settings} />
            </section>
          </div>
          {/* Stays in view beside the settings while they're edited. */}
          {manage && (
            <div className="min-w-0 xl:sticky xl:top-20">
              <TestPanel key={workspace.id} ready={!!settings.aiProvider} canAnswer={settings.canAnswer} botName={botName} />
            </div>
          )}
        </div>
      )}

      <ReplyDialog open={dialogOpen} onOpenChange={setDialogOpen} reply={editing} />
    </div>
  );
}
