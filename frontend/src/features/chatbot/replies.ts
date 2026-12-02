import type { QueryClient } from "@tanstack/react-query";
import { getListChatbotIntentsQueryKey } from "@/lib/api/generated/chatbot/chatbot";
import type { Intent, IntentRequest } from "@/lib/api/generated/model";

/** What the bot calls someone whose name it doesn't know (matches the backend). */
export const CONTACT = "คุณลูกค้า";

export const fillNames = (text: string, business: string, bot = "") =>
  text.replaceAll("{business}", business).replaceAll("{name}", CONTACT).replaceAll("{bot}", bot);

export const BLANK_REPLY: IntentRequest = { name: "", examples: [], replyText: "", active: true };

export const replyFields = (i: Intent): IntentRequest => ({
  name: i.name,
  examples: i.examples,
  replyText: i.replyText,
  active: i.active,
});

export const invalidateReplies = (queryClient: QueryClient, wid: string) =>
  queryClient.invalidateQueries({ queryKey: getListChatbotIntentsQueryKey(wid) });
