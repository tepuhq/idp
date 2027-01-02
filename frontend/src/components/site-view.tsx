"use client";

import Link from "next/link";
import { unstable_rethrow, useRouter } from "next/navigation";
import { startTransition, useActionState, useEffect, useId, useRef, useState } from "react";

import { deleteSiteAction, resumeSiteAction } from "@/app/actions";
import { DeleteSite } from "@/components/delete-site";
import { ErrorMessage } from "@/components/error-message";
import { ResumeSiteForm } from "@/components/resume-site-form";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { stepLabel } from "@/lib/steps";
import type { Site, TepuError } from "@/lib/tepu-types";

type Request = { action: "delete" } | { action: "resume"; title: string };
type Outcome = { action: Request["action"]; error?: TepuError };

// Next.js keeps the state of a page that was left. Without the key, a site
// created again would still appear as deleted.
export function SiteView({ site }: { site: Site }) {
  return <View key={useRouter().bfcacheId} site={site} />;
}

function View({ site }: { site: Site }) {
  // Blocks a second request even before React shows the pending state. The
  // dialog can still be clicked while it closes.
  const sending = useRef(false);
  // One state for both actions, so that only one runs at a time and only the
  // last result is shown.
  const [outcome, send, pending] = useActionState(
    async (_previous: Outcome | undefined, request: Request): Promise<Outcome> => {
      try {
        if (request.action === "delete") {
          const result = await deleteSiteAction(site.name);
          return { action: "delete", error: result.ok ? undefined : result.error };
        }
        const { error } = await resumeSiteAction(site.name, request.title);
        return { action: "resume", error };
      } catch (error) {
        unstable_rethrow(error);
        // The Next.js server did not answer, so the change may have been made.
        console.error(error);
        return { action: request.action, error: { kind: "result-unknown" } };
      } finally {
        sending.current = false;
      }
    },
    undefined,
  );
  const [running, setRunning] = useState<Request["action"]>();
  const request = (next: Request) => {
    if (sending.current) return;
    sending.current = true;
    setRunning(next.action);
    startTransition(() => send(next));
  };
  const error = outcome?.error;

  if (outcome?.action === "delete" && (!error || error.kind === "not-found")) {
    return <Deleted name={site.name} alreadyGone={error !== undefined} />;
  }

  return (
    <>
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-2xl font-semibold wrap-anywhere">{site.name}</h1>
        <Badge variant={site.status === "ready" ? "default" : "outline"}>
          {site.status === "ready" ? "Ready" : "Incomplete"}
        </Badge>
      </div>

      {outcome && error && !pending && (
        <ErrorMessage operation={outcome.action} error={error} name={site.name} />
      )}

      <Card>
        <CardHeader>
          <CardTitle>
            <h2>Steps</h2>
          </CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <ul className="flex flex-col gap-2">
            {site.steps.map((step) => (
              <li key={step.name} className="flex justify-between gap-4">
                <span>{stepLabel(step.name)}</span>
                <span className={step.done ? "text-muted-foreground" : "font-medium"}>
                  {step.done ? "Done" : "Missing"}
                </span>
              </li>
            ))}
          </ul>
          {site.status === "ready" && site.url && (
            <p>
              Published at{" "}
              <a href={site.url} target="_blank" rel="noreferrer" className="underline underline-offset-3 wrap-anywhere">
                {site.url}
              </a>
            </p>
          )}
        </CardContent>
      </Card>

      {error?.kind !== "not-managed" && (
        <>
          {site.status === "incomplete" && (
            <ResumeSiteForm
              disabled={pending}
              pending={pending && running === "resume"}
              onResume={(title) => request({ action: "resume", title })}
            />
          )}
          <DeleteSite
            name={site.name}
            disabled={pending}
            pending={pending && running === "delete"}
            onDelete={() => request({ action: "delete" })}
          />
        </>
      )}
    </>
  );
}

function Deleted({ name, alreadyGone }: { name: string; alreadyGone: boolean }) {
  const messageId = useId();
  const heading = useRef<HTMLHeadingElement>(null);

  // The button that had the focus is gone. Moving the focus here also makes
  // screen readers announce the result.
  useEffect(() => heading.current?.focus(), []);

  return (
    <>
      <h1
        ref={heading}
        tabIndex={-1}
        aria-describedby={messageId}
        className="text-2xl font-semibold outline-none wrap-anywhere"
      >
        {name}
      </h1>
      <p id={messageId} role="status">
        {alreadyGone ? `The site ${name} no longer exists.` : `The site ${name} was deleted.`}
      </p>
      <Link href="/" className={buttonVariants({ className: "self-start" })}>
        Create another site
      </Link>
    </>
  );
}
