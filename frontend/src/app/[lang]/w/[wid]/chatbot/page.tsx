"use client";

import { Tabs } from "@base-ui/react/tabs";
import { MessageCircleIcon, PlusIcon } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { ReplyDialog } from "@/features/chatbot/ReplyDialog";
import { ReplyList } from "@/features/chatbot/ReplyList";
import {
  CharacterSection,
  KnowledgeSection,
  RepliesSection,
  SaveBar,
  Section,
  TAB_FIELDS,
  useSettingsForm,
} from "@/features/chatbot/SettingsForm";
import { TestDialog, TestPanel, useTestChat } from "@/features/chatbot/TestPanel";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useGetChatbotSettings, useListChatbotIntents } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotSettings, Intent } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";

type Tab = keyof typeof TAB_FIELDS;

export default function ChatbotPage() {
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const { data: replies, error: repliesError } = useListChatbotIntents(workspace.id);
  const { data: settings, error: settingsError } = useGetChatbotSettings(workspace.id);
  const error = repliesError ?? settingsError;

  return error ? (
    <div className="flex flex-col gap-4">
      <Heading />
      <p className="text-sm text-destructive">{errorMessage(error)}</p>
    </div>
  ) : !replies || !settings ? (
    <div className="flex flex-col gap-4">
      <Heading />
      <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_26rem]">
        <Skeleton className="h-96 rounded-2xl" />
        <Skeleton className="h-96 rounded-3xl" />
      </div>
    </div>
  ) : (
    <Builder key={workspace.id} settings={settings} replies={replies} />
  );
}

/** The title and what the page is for, with whatever sits at the right. */
function Heading({ children }: { children?: React.ReactNode }) {
  const { t } = useI18n();
  return (
    <div className="flex items-center justify-between gap-3">
      <div>
        <h1 className="text-2xl font-semibold">{t.chatbot.title}</h1>
        <p className="text-base text-muted-foreground">{t.chatbot.subtitle}</p>
      </div>
      {children}
    </div>
  );
}

/** The settings in tabs on the left, and the pretend chat beside them. */
function Builder({ settings, replies }: { settings: ChatbotSettings; replies: Intent[] }) {
  const { locale, t } = useI18n();
  const { can } = useWorkspace();
  const manage = can("chatbot:manage");
  const f = useSettingsForm(settings);
  const [tab, setTab] = useState<Tab>("personality");
  const [chatOpen, setChatOpen] = useState(false);
  // Only listed for now: nothing is uploaded yet.
  const [files, setFiles] = useState<File[]>([]);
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
  const chat = useTestChat(!!settings.aiModel, bot);
  const dirty = (key: Tab) => TAB_FIELDS[key].some((field) => f.changed.includes(field));
  const addButton = manage && (
    <Button variant="outline" onClick={() => openReply(null)}>
      <PlusIcon />
      {t.chatbot.add}
    </Button>
  );

  const active = replies.filter((r) => r.active).length;
  const tabs: { key: Tab; label: string; badge?: string }[] = [
    { key: "personality", label: t.chatbot.tabs.personality },
    { key: "knowledge", label: t.chatbot.tabs.knowledge },
    { key: "custom", label: t.chatbot.tabs.custom, badge: replies.length ? `${active}/${replies.length}` : undefined },
  ];

  return (
    <div className="flex flex-col gap-4">
      <Heading>
        {/* Below `xl` the chat doesn't fit beside the settings, so it opens in a window. */}
        {manage && (
          <Button variant="outline" className="xl:hidden" onClick={() => setChatOpen(true)}>
            <MessageCircleIcon />
            {t.chatbot.testTitle}
          </Button>
        )}
      </Heading>

      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_26rem]">
        <div className="flex min-w-0 flex-col gap-4">
          <Tabs.Root value={tab} onValueChange={(v) => setTab(v as Tab)} className="overflow-hidden rounded-2xl border bg-card">
            <Tabs.List className="flex gap-1 overflow-x-auto border-b px-3 sm:px-4">
              {tabs.map(({ key, label, badge }) => (
                <Tabs.Tab
                  key={key}
                  value={key}
                  className="relative -mb-px flex shrink-0 cursor-pointer items-center gap-1.5 border-b-2 border-transparent px-2 py-3 text-sm font-medium whitespace-nowrap text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 data-active:border-primary data-active:text-primary"
                >
                  {label}
                  {badge && <span className="rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums">{badge}</span>}
                  {dirty(key) && <span className="size-1.5 rounded-full bg-primary" aria-label={t.chatbot.unsaved(1)} />}
                </Tabs.Tab>
              ))}
            </Tabs.List>
            <div className="p-4 sm:p-6">
              <Tabs.Panel value="personality" className="flex flex-col gap-8">
                <CharacterSection f={f} />
                <Separator />
                <RepliesSection f={f} />
              </Tabs.Panel>
              <Tabs.Panel value="knowledge">
                <KnowledgeSection f={f} files={files} onFiles={setFiles} />
              </Tabs.Panel>
              <Tabs.Panel value="custom">
                <Section title={t.chatbot.customTitle} hint={replies.length ? t.chatbot.emptyText : undefined} action={replies.length > 0 && addButton}>
                  {replies.length ? (
                    <ReplyList replies={replies} onOpen={openReply} />
                  ) : (
                    <EmptyState title={t.chatbot.emptyTitle} text={t.chatbot.emptyText} action={addButton} />
                  )}
                </Section>
              </Tabs.Panel>
            </div>
          </Tabs.Root>
          <SaveBar f={f} />
        </div>

        {/* Stays in view beside the settings while they're edited. */}
        {manage && (
          <div className="min-w-0 xl:sticky xl:top-20">
            <TestPanel chat={chat} />
          </div>
        )}
      </div>

      {manage && <TestDialog chat={chat} open={chatOpen} onOpenChange={setChatOpen} />}
      <ReplyDialog open={dialogOpen} onOpenChange={setDialogOpen} reply={editing} />
    </div>
  );
}
