"use client";

import { useQueryClient } from "@tanstack/react-query";
import { CheckIcon } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { getGetChatbotSettingsQueryKey, useUpdateChatbotSettings } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotPersonality, ChatbotSettings } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { cn } from "@/lib/utils";
import { CharacterAvatar } from "./CharacterAvatar";
import { fillNames } from "./replies";
import { Bubble } from "./ReplyView";

type Form = {
  personality: string;
  greetingText: string;
  offTopicText: string;
  handoffText: string;
  goodbyeText: string;
  knowledge: string;
};
export type Reply = "greetingText" | "offTopicText" | "handoffText" | "goodbyeText";
const REPLIES: Reply[] = ["greetingText", "offTopicText", "handoffText", "goodbyeText"];
const MAX_REPLY = 2000;
const MAX_KNOWLEDGE = 5000;

const toForm = (s: ChatbotSettings): Form => ({
  personality: s.personality,
  greetingText: s.greetingText,
  offTopicText: s.offTopicText,
  handoffText: s.handoffText,
  goodbyeText: s.goodbyeText,
  knowledge: s.knowledge,
});

/** The settings the Character, Replies and Business info tabs edit together, saved at once. */
export function useSettingsForm(settings: ChatbotSettings) {
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { t } = useI18n();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const saved = toForm(settings);
  const [form, setForm] = useState(saved);
  const changed = (Object.keys(saved) as (keyof Form)[]).filter((k) => form[k] !== saved[k]);
  const persona = (key: string) => settings.personalities.find((p) => p.key === key);

  const update = useUpdateChatbotSettings({
    mutation: {
      onSuccess: (next) => {
        toast.success(t.chatbot.settings.saved);
        queryClient.setQueryData(getGetChatbotSettingsQueryKey(workspace.id), next);
        setForm(toForm(next));
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  return {
    form,
    set: (key: keyof Form, value: string) => setForm((f) => ({ ...f, [key]: value })),
    changed,
    manage: can("chatbot:manage"),
    personalities: settings.personalities,
    current: persona(form.personality),
    /** Picking a character swaps in its replies, except the ones the owner wrote. */
    pick: (next: ChatbotPersonality) => {
      const from = persona(form.personality);
      if (!from || from.key === next.key) return;
      setForm((f) => {
        const swapped = { ...f, personality: next.key };
        for (const key of REPLIES) if (f[key] === from[key]) swapped[key] = next[key];
        return swapped;
      });
    },
    valid: REPLIES.every((k) => form[k].trim() !== ""),
    pending: update.isPending,
    discard: () => setForm(saved),
    save: () =>
      update.mutate({
        wid: workspace.id,
        data: { ...form, personality: form.personality as ChatbotPersonality["key"] },
      }),
  };
}

export type SettingsForm = ReturnType<typeof useSettingsForm>;

/** Which settings each tab holds, to mark a tab with unsaved changes. */
export const TAB_FIELDS = {
  character: ["personality"],
  replies: REPLIES,
  knowledge: ["knowledge"],
} as const;

/** The four characters as portraits, and the greeting the chosen one opens with. */
export function CharacterSection({ f }: { f: SettingsForm }) {
  const { locale, t } = useI18n();
  const { workspace } = useWorkspace();
  const s = t.chatbot.settings;
  const name = (p: ChatbotPersonality) => (locale === "th" ? p.thaiName : p.name);

  return (
    <div className="flex flex-col gap-6">
      <div role="radiogroup" aria-label={s.personality} className="grid grid-cols-2 gap-3 md:grid-cols-4">
        {f.personalities.map((p) => {
          const on = p.key === f.form.personality;
          return (
            <button
              key={p.key}
              type="button"
              role="radio"
              aria-checked={on}
              disabled={!f.manage}
              onClick={() => f.pick(p)}
              className={cn(
                "group relative flex flex-col overflow-hidden rounded-2xl border bg-card text-left transition outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                on ? "border-primary ring-2 ring-primary" : "enabled:hover:border-foreground/20 enabled:hover:shadow-sm",
                !f.manage && !on && "opacity-60",
              )}
            >
              <span className={cn("block transition-colors", on ? "bg-secondary" : "bg-muted group-enabled:group-hover:bg-secondary/60")}>
                <CharacterAvatar personality={p.key} className="w-full bg-transparent" />
              </span>
              {on && (
                <span className="absolute top-2.5 right-2.5 flex size-6 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-sm">
                  <CheckIcon className="size-4" />
                </span>
              )}
              <span className="flex flex-col gap-0.5 px-3 py-2.5">
                <span className="truncate font-semibold">{name(p)}</span>
                <span className="truncate text-xs text-muted-foreground">
                  {s.tone[p.friendly ? "friendly" : "professional"]} · {p.female ? "ค่ะ" : "ครับ"}
                </span>
              </span>
            </button>
          );
        })}
      </div>

      {f.current && (
        <div className="flex flex-col gap-2 rounded-2xl bg-surface p-4">
          <p className="text-xs font-medium text-muted-foreground">{t.chatbot.preview}</p>
          <div className="flex items-end gap-2">
            <CharacterAvatar personality={f.current.key} className="size-8 rounded-full" />
            <Bubble from="bot">{fillNames(f.form.greetingText, workspace.name, name(f.current))}</Bubble>
          </div>
        </div>
      )}
    </div>
  );
}

/** The fixed replies, each with a way back to the character's own. */
export function RepliesSection({ f }: { f: SettingsForm }) {
  const { locale, t } = useI18n();
  const s = t.chatbot.settings;
  const labels: Record<Reply, string> = { greetingText: s.greeting, offTopicText: s.offTopic, handoffText: s.handoff, goodbyeText: s.goodbye };

  return (
    <div className="flex flex-col gap-5">
      {REPLIES.map((key) => (
        <div key={key} className="flex flex-col gap-1.5">
          <div className="flex items-center justify-between gap-2">
            <Label htmlFor={`chatbot-${key}`}>{labels[key]}</Label>
            {f.manage && f.current && f.form[key] !== f.current[key] && (
              <button type="button" className="text-xs text-primary hover:underline" onClick={() => f.set(key, f.current![key])}>
                {s.useDefault(locale === "th" ? f.current.thaiName : f.current.name)}
              </button>
            )}
          </div>
          <Textarea
            id={`chatbot-${key}`}
            className="min-h-16"
            maxLength={MAX_REPLY}
            value={f.form[key]}
            disabled={!f.manage}
            aria-invalid={f.form[key].trim() === "" || undefined}
            onChange={(e) => f.set(key, e.target.value)}
          />
        </div>
      ))}
      <p className="text-xs text-muted-foreground">{s.placeholders}</p>
    </div>
  );
}

/** What the AI may tell customers about the business that the rooms don't hold. */
export function KnowledgeSection({ f }: { f: SettingsForm }) {
  const { t } = useI18n();
  const s = t.chatbot.settings;
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor="chatbot-knowledge">{s.knowledge}</Label>
      <p className="text-xs text-muted-foreground">{t.chatbot.knowledgeHint}</p>
      <Textarea
        id="chatbot-knowledge"
        className="mt-1 min-h-64"
        maxLength={MAX_KNOWLEDGE}
        placeholder={s.knowledgePlaceholder}
        value={f.form.knowledge}
        disabled={!f.manage}
        onChange={(e) => f.set("knowledge", e.target.value)}
      />
      <p className="self-end text-xs text-muted-foreground tabular-nums">
        {f.form.knowledge.length.toLocaleString()} / {MAX_KNOWLEDGE.toLocaleString()}
      </p>
    </div>
  );
}

/** Stays at the bottom of the screen while something is unsaved. */
export function SaveBar({ f }: { f: SettingsForm }) {
  const { t } = useI18n();
  if (!f.manage || f.changed.length === 0) return null;
  return (
    <div className="sticky bottom-4 z-20 flex items-center justify-between gap-3 rounded-2xl border bg-card px-4 py-2.5 shadow-lg">
      <p className="flex items-center gap-2 text-sm">
        <span className="size-2 rounded-full bg-primary" aria-hidden />
        {t.chatbot.unsaved(f.changed.length)}
      </p>
      <div className="flex gap-2">
        <Button type="button" variant="ghost" disabled={f.pending} onClick={f.discard}>
          {t.chatbot.discard}
        </Button>
        <Button type="button" disabled={!f.valid || f.pending} onClick={f.save}>
          {f.pending ? t.chatbot.saving : t.chatbot.save}
        </Button>
      </div>
    </div>
  );
}
