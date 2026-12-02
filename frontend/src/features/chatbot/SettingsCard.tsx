"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { getGetChatbotSettingsQueryKey, useUpdateChatbotSettings } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotSettings } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";

const LEVELS = [50, 60, 70, 80, 90];

type Form = { level: string; knowledge: string; greetingText: string; offTopicText: string; handoffText: string };
type TextField = Exclude<keyof Form, "level">;

const toForm = (s: ChatbotSettings): Form => ({
  level: String(Math.round(s.confidenceThreshold * 100)),
  knowledge: s.knowledge,
  greetingText: s.greetingText,
  offTopicText: s.offTopicText,
  handoffText: s.handoffText,
});

/** What the AI may use about the business, what the bot says in fixed cases, and how sure it must be. */
export function SettingsCard({ settings }: { settings: ChatbotSettings }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const manage = can("chatbot:manage");
  const saved = toForm(settings);
  const [form, setForm] = useState(saved);
  const changed = (Object.keys(saved) as (keyof Form)[]).some((k) => form[k] !== saved[k]);
  // A level saved some other way stays on offer.
  const levels = [...new Set([...LEVELS, Number(saved.level)])].sort((a, b) => a - b);
  const s = t.chatbot.settings;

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
      <Label htmlFor={`chatbot-${key}`}>{label}</Label>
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
            confidenceThreshold: Number(form.level) / 100,
            knowledge: form.knowledge,
            greetingText: form.greetingText,
            offTopicText: form.offTopicText,
            handoffText: form.handoffText,
          },
        });
      }}
    >
      <div className="flex flex-col gap-3 p-4 sm:p-5">
        {text("knowledge", s.knowledge, s.knowledgeHint, 5000, true)}
        {text("greetingText", s.greeting, s.greetingHint, 2000)}
        {text("offTopicText", s.offTopic, s.offTopicHint, 2000)}
        {text("handoffText", s.handoff, s.handoffHint, 2000)}
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="chatbot-level">{s.level}</Label>
          <SelectField
            id="chatbot-level"
            className="w-40"
            value={form.level}
            disabled={!manage}
            options={levels.map((l) => ({ value: String(l), label: `${l}%` }))}
            onChange={(level) => setForm((f) => ({ ...f, level }))}
          />
          <p className="text-xs text-muted-foreground">{s.levelHint}</p>
        </div>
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
