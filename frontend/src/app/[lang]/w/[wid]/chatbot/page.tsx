"use client";

import { Tabs } from "@base-ui/react/tabs";
import { PlusIcon, SparklesIcon } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ReplyDialog } from "@/features/chatbot/ReplyDialog";
import { ReplyList } from "@/features/chatbot/ReplyList";
import {
  CharacterSection,
  KnowledgeSection,
  RepliesSection,
  SaveBar,
  TAB_FIELDS,
  useSettingsForm,
} from "@/features/chatbot/SettingsForm";
import { TestPanel } from "@/features/chatbot/TestPanel";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useGetChatbotSettings, useListChatbotIntents } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotSettings, Intent } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";

type Tab = "character" | "replies" | "knowledge" | "custom";

export default function ChatbotPage() {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const { data: replies, error: repliesError } = useListChatbotIntents(workspace.id);
  const { data: settings, error: settingsError } = useGetChatbotSettings(workspace.id);
  const error = repliesError ?? settingsError;

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">{t.chatbot.title}</h1>
        {settings && (
          <span className="flex items-center gap-1.5 rounded-full border bg-card px-3 py-1 text-xs text-muted-foreground">
            <SparklesIcon className="size-3.5" />
            {settings.aiModel ? t.chatbot.aiModel(settings.aiModel) : t.chatbot.noAI}
          </span>
        )}
      </div>

      {error ? (
        <p className="text-sm text-destructive">{errorMessage(error)}</p>
      ) : !replies || !settings ? (
        <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_26rem]">
          <Skeleton className="h-96 rounded-2xl" />
          <Skeleton className="h-96 rounded-3xl" />
        </div>
      ) : (
        <Builder key={workspace.id} settings={settings} replies={replies} />
      )}
    </div>
  );
}

/** The settings in tabs on the left, and the pretend chat beside them. */
function Builder({ settings, replies }: { settings: ChatbotSettings; replies: Intent[] }) {
  const { locale, t } = useI18n();
  const { can } = useWorkspace();
  const manage = can("chatbot:manage");
  const f = useSettingsForm(settings);
  const [tab, setTab] = useState<Tab>("character");
  // Kept after the dialog closes, so it doesn't change while it fades.
  const [editing, setEditing] = useState<Intent | null>(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const openReply = (reply: Intent | null) => {
    setEditing(reply);
    setDialogOpen(true);
  };

  // The chat speaks as the saved character; the one being picked shows in the preview.
  const saved = settings.personalities.find((p) => p.key === settings.personality)!;
  const bot = { key: saved.key, name: locale === "th" ? saved.thaiName : saved.name };
  const dirty = (key: keyof typeof TAB_FIELDS) => TAB_FIELDS[key].some((field) => f.changed.includes(field));
  const active = replies.filter((r) => r.active).length;
  const addButton = manage && (
    <Button variant="outline" onClick={() => openReply(null)}>
      <PlusIcon />
      {t.chatbot.add}
    </Button>
  );

  const tabs: { key: Tab; label: string; badge?: string; dot?: boolean }[] = [
    { key: "character", label: t.chatbot.tabs.character, dot: dirty("character") },
    { key: "replies", label: t.chatbot.tabs.replies, dot: dirty("replies") },
    { key: "knowledge", label: t.chatbot.tabs.knowledge, dot: dirty("knowledge") },
    { key: "custom", label: t.chatbot.tabs.custom, badge: replies.length ? `${active}/${replies.length}` : undefined },
  ];

  return (
    <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_26rem]">
      <div className="flex min-w-0 flex-col gap-4">
        <Tabs.Root value={tab} onValueChange={(v) => setTab(v as Tab)} className="overflow-hidden rounded-2xl border bg-card">
          <Tabs.List className="flex gap-1 overflow-x-auto border-b px-3 sm:px-4">
            {tabs.map(({ key, label, badge, dot }) => (
              <Tabs.Tab
                key={key}
                value={key}
                className="relative -mb-px flex shrink-0 cursor-pointer items-center gap-1.5 border-b-2 border-transparent px-2 py-3 text-sm font-medium whitespace-nowrap text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 data-active:border-primary data-active:text-primary"
              >
                {label}
                {badge && <span className="rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums">{badge}</span>}
                {dot && <span className="size-1.5 rounded-full bg-primary" aria-label={t.chatbot.unsaved(1)} />}
              </Tabs.Tab>
            ))}
          </Tabs.List>
          <div className="p-4 sm:p-6">
            <Tabs.Panel value="character">
              <CharacterSection f={f} />
            </Tabs.Panel>
            <Tabs.Panel value="replies">
              <RepliesSection f={f} />
            </Tabs.Panel>
            <Tabs.Panel value="knowledge">
              <KnowledgeSection f={f} />
            </Tabs.Panel>
            <Tabs.Panel value="custom" className="flex flex-col gap-4">
              {replies.length ? (
                <>
                  <div className="flex items-center justify-between gap-3">
                    <p className="text-sm text-muted-foreground">{t.chatbot.emptyText}</p>
                    {addButton}
                  </div>
                  <ReplyList replies={replies} onOpen={openReply} />
                </>
              ) : (
                <EmptyState title={t.chatbot.emptyTitle} text={t.chatbot.emptyText} action={addButton} />
              )}
            </Tabs.Panel>
          </div>
        </Tabs.Root>
        <SaveBar f={f} />
      </div>

      {/* Stays in view beside the settings while they're edited. */}
      {manage && (
        <div className="min-w-0 xl:sticky xl:top-20">
          <TestPanel ready={!!settings.aiModel} bot={bot} />
        </div>
      )}

      <ReplyDialog open={dialogOpen} onOpenChange={setDialogOpen} reply={editing} />
    </div>
  );
}
