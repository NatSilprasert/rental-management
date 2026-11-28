import type { Metadata } from "next";
import Link from "next/link";
import { Brand } from "@/components/Brand";

export const metadata: Metadata = {
  title: "Privacy Policy · Rentique",
  description: "What Rentique collects, why, and your choices",
};

// Keep this in step with what the system really stores. Update it before
// shipping a feature that collects anything new (rooms, photos, LINE chats, AI).
const LAST_UPDATED = "28 November 2026";

// TODO before launch: fill in the operator and contact details, then have the
// text reviewed and remove the draft notice.
const OPERATOR = "[Operator name to be added]";
const CONTACT = "[Contact email to be added]";

const SECTIONS: { title: string; body: React.ReactNode }[] = [
  {
    title: "Who we are",
    body: (
      <p>
        Rentique is a tool for managing rental properties, operated by {OPERATOR}. We decide how the personal data
        described here is used. You can reach us at {CONTACT}.
      </p>
    ),
  },
  {
    title: "What we collect",
    body: (
      <ul>
        <li>
          <strong>From your Google account:</strong> your name, email address, profile picture link and Google account
          identifier. We never receive your Google password, and we do not access your Gmail, Drive, Calendar or
          contacts.
        </li>
        <li>
          <strong>Workspace information:</strong> workspace names, who belongs to each workspace and their role.
        </li>
        <li>
          <strong>Invitations:</strong> the email address you invite, the role, who sent the invitation and when it
          expires.
        </li>
        <li>
          <strong>How you heard about us:</strong> your answer to this question, asked when you set up your first workspace.
        </li>
        <li>
          <strong>Sign-in records:</strong> your IP address, browser details and session expiry time.
        </li>
        <li>
          <strong>Server logs:</strong> the time, type and result of requests, used to find and fix problems.
        </li>
      </ul>
    ),
  },
  {
    title: "Why we use it",
    body: (
      <ul>
        <li>To sign you in and show your profile.</li>
        <li>To run your workspaces and control what each member can do.</li>
        <li>To keep the service secure and working.</li>
        <li>To learn how people find Rentique, using your setup answer.</li>
      </ul>
    ),
  },
  {
    title: "Legal basis",
    body: (
      <p>
        Under Thailand’s Personal Data Protection Act (PDPA), we use account, workspace and invitation data because it
        is needed to provide the service you ask for. We use sign-in records and server logs for our legitimate interest
        in keeping the service secure. We also rely on legitimate interest to use your answer about how you heard
        about us, to understand how people find Rentique.
      </p>
    ),
  },
  {
    title: "Cookies",
    body: (
      <p>
        We only use cookies that sign-in needs. A session cookie keeps you signed in for up to 30 days and is renewed
        while you keep using Rentique. A few short-lived cookies, lasting up to 10 minutes, protect the Google sign-in
        step. We do not use advertising or analytics cookies.
      </p>
    ),
  },
  {
    title: "Who can see it",
    body: (
      <ul>
        <li>Members of a workspace can see each other’s name, email address, profile picture and role.</li>
        <li>People who manage a workspace can also see pending invitations.</li>
        <li>
          Google handles sign-in and serves your profile picture, under{" "}
          <a href="https://policies.google.com/privacy" target="_blank" rel="noreferrer">
            Google’s Privacy Policy
          </a>
          .
        </li>
        <li>Providers that host our servers process data on our behalf.</li>
        <li>We do not sell your personal data or share it for advertising.</li>
      </ul>
    ),
  },
  {
    title: "How long we keep it",
    body: (
      <p>
        We keep account and workspace data while your account is in use. Signing out deletes that session. Deleting a
        workspace removes everyone’s access, but its data stays in our database until you ask us to erase it. Expired
        sessions no longer work, although their records may remain until we clean them up.
      </p>
    ),
  },
  {
    title: "Security",
    body: (
      <p>
        We store only a scrambled form (hash) of sign-in and invitation tokens, keep the session cookie out of reach of
        page scripts, and check your permissions on every request. No system is perfectly secure.
      </p>
    ),
  },
  {
    title: "Your rights",
    body: (
      <p>
        You may ask to see, correct, receive a copy of, or delete your personal data, and to object to or limit how we
        use it. Send your request to {CONTACT}. You may also complain to Thailand’s Office of the Personal Data
        Protection Committee.
      </p>
    ),
  },
  {
    title: "Changes",
    body: <p>When this policy changes we will update this page and the date at the top.</p>,
  },
];

export default function PrivacyPage() {
  return (
    <div className="flex flex-1 flex-col">
      <header className="flex h-14 items-center justify-between border-b bg-card px-4 sm:h-20 sm:px-6 lg:px-16">
        <Brand href="/" />
        <Link href="/" className="text-sm font-semibold text-primary hover:underline">
          Back to Rentique
        </Link>
      </header>
      <main className="mx-auto w-full max-w-3xl px-4 py-5 sm:px-6 sm:py-12">
        <article className="rounded-xl border bg-card px-4 py-5 sm:px-10 sm:py-8">
          <h1 className="text-2xl">Privacy Policy</h1>
          <p className="mt-2 text-sm text-muted-foreground">Last updated: {LAST_UPDATED}</p>
          <p className="mt-4 rounded-md bg-highlight px-4 py-3 text-sm text-highlight-foreground">
            Draft: not yet reviewed and missing contact details
          </p>

          {SECTIONS.map((section) => (
            <section
              key={section.title}
              className="mt-8 flex flex-col gap-3 [&_a]:text-primary [&_a]:underline [&_li]:ml-5 [&_li]:list-disc [&_strong]:font-semibold [&_ul]:flex [&_ul]:flex-col [&_ul]:gap-2"
            >
              <h2 className="text-xl">{section.title}</h2>
              {section.body}
            </section>
          ))}
        </article>
      </main>
    </div>
  );
}
