"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { getGetChatbotSettingsQueryKey, useUpdateChatbotSettings } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotPersonality, ChatbotSettings } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { cn } from "@/lib/utils";
import { useToast } from "@/lib/useToast";

type Form = { personality: string; knowledge: string; greetingText: string; offTopicText: string; handoffText: string };
type TextField = "knowledge" | "greetingText" | "offTopicText" | "handoffText";
type Reply = "greetingText" | "offTopicText" | "handoffText";
const REPLIES: Reply[] = ["greetingText", "offTopicText", "handoffText"];

const toForm = (s: ChatbotSettings): Form => ({
  personality: s.personality,
  knowledge: s.knowledge,
  greetingText: s.greetingText,
  offTopicText: s.offTopicText,
  handoffText: s.handoffText,
});

/** Who the bot speaks as, what the AI may use about the business, and what the bot says in fixed cases. */
export function SettingsCard({ settings }: { settings: ChatbotSettings }) {
  const { locale, t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const manage = can("chatbot:manage");
  const saved = toForm(settings);
  const [form, setForm] = useState(saved);
  const changed = (Object.keys(saved) as (keyof Form)[]).some((k) => form[k] !== saved[k]);
  const s = t.chatbot.settings;
  const persona = (key: string) => settings.personalities.find((p) => p.key === key);
  const current = persona(form.personality);

  /** Picking a character swaps in its replies, except the ones the owner wrote. */
  const pick = (next: ChatbotPersonality) => {
    const from = persona(form.personality);
    if (!from || from.key === next.key) return;
    setForm((f) => {
      const swapped = { ...f, personality: next.key };
      for (const key of REPLIES) if (f[key] === from[key]) swapped[key] = next[key];
      return swapped;
    });
  };

  const update = useUpdateChatbotSettings({
    mutation: {
      onSuccess: (next) => {
        toast.success(s.saved);
        queryClient.setQueryData(getGetChatbotSettingsQueryKey(workspace.id), next);
        setForm(toForm(next));
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  const text = (key: TextField, label: string, hint: string, max: number, tall = false) => (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <Label htmlFor={`chatbot-${key}`}>{label}</Label>
        {manage && current && key !== "knowledge" && form[key] !== current[key] && (
          <button
            type="button"
            className="text-xs text-primary hover:underline"
            onClick={() => setForm((f) => ({ ...f, [key]: current[key] }))}
          >
            {s.useDefault(locale === "th" ? current.thaiName : current.name)}
          </button>
        )}
      </div>
      <Textarea
        id={`chatbot-${key}`}
        className={tall ? "min-h-28" : "min-h-16"}
        maxLength={max}
        value={form[key]}
        disabled={!manage}
        onChange={(e) => setForm((f) => ({ ...f, [key]: e.target.value }))}
      />
      <p className="text-xs text-muted-foreground">{hint}</p>
    </div>
  );

  return (
    <form
      className="overflow-hidden rounded-xl border bg-card"
      onSubmit={(e) => {
        e.preventDefault();
        update.mutate({
          wid: workspace.id,
          data: {
            personality: form.personality as ChatbotPersonality["key"],
            knowledge: form.knowledge,
            greetingText: form.greetingText,
            offTopicText: form.offTopicText,
            handoffText: form.handoffText,
          },
        });
      }}
    >
      <div className="flex flex-col gap-3 p-4 sm:p-5">
        <div className="flex flex-col gap-1.5">
          <Label id="chatbot-personality">{s.personality}</Label>
          <div role="radiogroup" aria-labelledby="chatbot-personality" className="grid gap-2 sm:grid-cols-2">
            {settings.personalities.map((p) => {
              const on = p.key === form.personality;
              const name = locale === "th" ? p.thaiName : p.name;
              return (
                <button
                  key={p.key}
                  type="button"
                  role="radio"
                  aria-checked={on}
                  disabled={!manage}
                  onClick={() => pick(p)}
                  className={cn(
                    "flex flex-col items-start gap-0.5 rounded-lg border bg-background px-3 py-2 text-left transition-colors",
                    on ? "border-primary ring-1 ring-primary" : "enabled:hover:bg-accent",
                    !manage && "opacity-70",
                  )}
                >
                  <span className="text-sm font-semibold">
                    {name}
                    {locale === "th" && <span className="ml-1.5 font-normal text-muted-foreground">{p.name}</span>}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {s.tone[p.friendly ? "friendly" : "professional"]} · {s.voice[p.female ? "female" : "male"]}
                  </span>
                  <span className="text-xs text-muted-foreground">{s.toneText[p.friendly ? "friendly" : "professional"]}</span>
                </button>
              );
            })}
          </div>
          <p className="text-xs text-muted-foreground">{s.personalityHint}</p>
        </div>
        {text("knowledge", s.knowledge, s.knowledgeHint, 5000, true)}
        {text("greetingText", s.greeting, s.greetingHint, 2000)}
        {text("offTopicText", s.offTopic, s.offTopicHint, 2000)}
        {text("handoffText", s.handoff, s.handoffHint, 2000)}
      </div>
      {manage && (
        <div className="flex justify-end gap-2 border-t bg-muted/50 px-4 py-2 sm:px-5">
          <Button type="button" variant="ghost" disabled={!changed || update.isPending} onClick={() => setForm(saved)}>
            {t.common.cancel}
          </Button>
          <Button
            type="submit"
            disabled={!changed || !form.greetingText.trim() || !form.offTopicText.trim() || !form.handoffText.trim() || update.isPending}
          >
            {t.chatbot.save}
          </Button>
        </div>
      )}
    </form>
  );
}
