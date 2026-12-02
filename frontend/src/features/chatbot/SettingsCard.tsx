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

type Form = { personality: string; knowledge: string; greetingText: string; offTopicText: string; handoffText: string; goodbyeText: string };
type TextField = "knowledge" | "greetingText" | "offTopicText" | "handoffText" | "goodbyeText";
type Reply = "greetingText" | "offTopicText" | "handoffText" | "goodbyeText";
const REPLIES: Reply[] = ["greetingText", "offTopicText", "handoffText", "goodbyeText"];

const toForm = (s: ChatbotSettings): Form => ({
  personality: s.personality,
  knowledge: s.knowledge,
  greetingText: s.greetingText,
  offTopicText: s.offTopicText,
  handoffText: s.handoffText,
  goodbyeText: s.goodbyeText,
});

/** Who the bot speaks as, what it says in fixed cases, and what the AI may use about the business. */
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

  const text = (key: TextField, label: string, max: number, tall = false, placeholder?: string) => (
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
        placeholder={placeholder}
        value={form[key]}
        disabled={!manage}
        onChange={(e) => setForm((f) => ({ ...f, [key]: e.target.value }))}
      />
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
            goodbyeText: form.goodbyeText,
          },
        });
      }}
    >
      <div className="flex flex-col gap-5 p-4 sm:p-5">
        <div role="radiogroup" aria-label={s.personality} className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {settings.personalities.map((p) => {
            const on = p.key === form.personality;
            return (
              <button
                key={p.key}
                type="button"
                role="radio"
                aria-checked={on}
                disabled={!manage}
                onClick={() => pick(p)}
                className={cn(
                  "group relative flex flex-col gap-2 rounded-xl border bg-background p-1.5 text-left transition-shadow outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                  on ? "border-primary ring-2 ring-primary" : "enabled:hover:shadow-md",
                  !manage && !on && "opacity-60",
                )}
              >
                <CharacterAvatar personality={p.key} className="w-full rounded-lg" />
                {on && (
                  <span className="absolute top-3 right-3 flex size-5 items-center justify-center rounded-full bg-primary text-primary-foreground">
                    <CheckIcon className="size-3.5" />
                  </span>
                )}
                <span className="flex flex-col px-1.5 pb-1">
                  <span className="text-sm font-semibold">{locale === "th" ? p.thaiName : p.name}</span>
                  <span className="text-xs text-muted-foreground">
                    {s.tone[p.friendly ? "friendly" : "professional"]} · {p.female ? "ค่ะ" : "ครับ"}
                  </span>
                </span>
              </button>
            );
          })}
        </div>

        {current && (
          <div className="flex items-end gap-2">
            <CharacterAvatar personality={current.key} className="size-8 rounded-full" />
            <Bubble from="bot">{fillNames(form.greetingText, workspace.name, locale === "th" ? current.thaiName : current.name)}</Bubble>
          </div>
        )}

        <div className="flex flex-col gap-3 border-t pt-5">
          {text("greetingText", s.greeting, 2000)}
          {text("offTopicText", s.offTopic, 2000)}
          {text("handoffText", s.handoff, 2000)}
          {text("goodbyeText", s.goodbye, 2000)}
          <p className="text-xs text-muted-foreground">{s.placeholders}</p>
          {text("knowledge", s.knowledge, 5000, true, s.knowledgePlaceholder)}
        </div>
      </div>
      {manage && (
        <div className="flex justify-end gap-2 border-t bg-muted/50 px-4 py-2 sm:px-5">
          <Button type="button" variant="ghost" disabled={!changed || update.isPending} onClick={() => setForm(saved)}>
            {t.common.cancel}
          </Button>
          <Button
            type="submit"
            disabled={!changed || !form.greetingText.trim() || !form.offTopicText.trim() || !form.handoffText.trim() || !form.goodbyeText.trim() || update.isPending}
          >
            {t.chatbot.save}
          </Button>
        </div>
      )}
    </form>
  );
}
