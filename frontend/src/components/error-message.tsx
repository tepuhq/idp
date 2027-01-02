"use client";

import Link from "next/link";
import type { ReactNode } from "react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { stepLabel } from "@/lib/steps";
import type { TepuError } from "@/lib/tepu-types";

export type Operation = "create" | "inspect" | "delete" | "resume";

type Text = { title: string; next: ReactNode };

// Says what happened and what to do next. Only `invalid` shows the text of Go.
export function ErrorMessage({
  operation,
  error,
  name,
}: {
  operation: Operation;
  error: TepuError;
  name: string;
}) {
  const { title, next } = describe[operation](error, name);

  return (
    <Alert variant="destructive">
      <AlertTitle>{title}</AlertTitle>
      <AlertDescription className="wrap-anywhere">{next}</AlertDescription>
    </Alert>
  );
}

const describe: Record<Operation, (error: TepuError, name: string) => Text> = {
  create: describeCreate,
  inspect: describeInspect,
  delete: describeDelete,
  resume: describeResume,
};

function describeCreate(error: TepuError, name: string): Text {
  const page = <SiteLink name={name} />;

  switch (error.kind) {
    case "invalid":
      return { title: error.message, next: "Nothing was created. Correct it and send again." };
    case "already-ready":
      return { title: `The site ${name} already exists.`, next: <>Open {page}, or choose another name.</> };
    case "already-incomplete":
      return {
        title: `The site ${name} already exists and is incomplete.`,
        next: <>Nothing was changed. Open {page} to resume or delete it.</>,
      };
    case "not-managed":
      return {
        title: `The name ${name} is not available.`,
        next: "It is used by something that Tepu did not create. Choose another name.",
      };
    case "step-failed":
      return {
        title: `The creation failed in the step: ${stepLabel(error.step)}.`,
        next: <>Open {page} to see what was done.</>,
      };
    case "state-unknown":
      return {
        title: `The state of the site ${name} could not be read.`,
        next: "The creation was not sent. Try again.",
      };
    case "result-unknown":
      return {
        title: "The creation was sent, but its result is unknown.",
        next: <>Open {page} before trying again.</>,
      };
    case "unavailable":
      return {
        title: "Tepu is not available.",
        next: "Nothing was sent. Check that Tepu is running, and try again.",
      };
    default:
      return {
        title: "Something unexpected happened in Tepu.",
        next: <>Open {page} to see its state, and look at the log of Tepu.</>,
      };
  }
}

function describeInspect(error: TepuError, name: string): Text {
  const create = <Link href="/">Create a site</Link>;

  switch (error.kind) {
    case "invalid":
      return { title: error.message, next: <>No site can have this name. {create}</> };
    case "not-found":
      return { title: `The site ${name} does not exist.`, next: create };
    case "not-managed":
      return {
        title: `Tepu does not manage ${name}.`,
        next: "Something with this name exists, but Tepu did not create it, so there are no actions here.",
      };
    case "state-unknown":
      return {
        title: "The state of the site could not be read.",
        next: <>It is unknown if the site exists and if it is ready. <ReloadButton>Try again</ReloadButton></>,
      };
    case "unavailable":
      return {
        title: "Tepu is not available.",
        next: <>The state of the site is unknown. Check that Tepu is running. <ReloadButton>Try again</ReloadButton></>,
      };
    default:
      return {
        title: "Something unexpected happened in Tepu.",
        next: <>The state of the site is unknown. Look at the log of Tepu. <ReloadButton>Try again</ReloadButton></>,
      };
  }
}

// `not-found` is not an error here: the site view shows it as deleted.
function describeDelete(error: TepuError, name: string): Text {
  switch (error.kind) {
    case "invalid":
      return { title: error.message, next: "Nothing was deleted." };
    case "not-managed":
      return notManagedAnymore(name);
    case "step-failed":
      return {
        title: `The deletion failed in the step: ${stepLabel(error.step)}.`,
        next: "What was already deleted stays deleted. You can request the deletion again.",
      };
    case "state-unknown":
    case "result-unknown":
      return {
        title: "The result of the deletion is unknown.",
        next: <>Reload the page before trying again. <ReloadButton>Reload</ReloadButton></>,
      };
    case "unavailable":
      return {
        title: "Tepu is not available.",
        next: "The deletion was not sent. Check that Tepu is running, and try again.",
      };
    default:
      return unexpectedChange("deletion");
  }
}

function describeResume(error: TepuError, name: string): Text {
  switch (error.kind) {
    case "invalid":
      return { title: error.message, next: "Nothing was changed. Correct it and send again." };
    case "already-ready":
      return {
        title: `The site ${name} was already complete.`,
        next: "Nothing was changed. This page shows its current state.",
      };
    case "not-managed":
      return notManagedAnymore(name);
    case "step-failed":
      return {
        title: `Resuming failed in the step: ${stepLabel(error.step)}.`,
        next: "This page shows the current steps. You can resume it again.",
      };
    case "state-unknown":
    case "result-unknown":
      return {
        title: "The result of resuming is unknown.",
        next: <>Reload the page before trying again. <ReloadButton>Reload</ReloadButton></>,
      };
    case "unavailable":
      return {
        title: "Tepu is not available.",
        next: "Nothing was sent. Check that Tepu is running, and try again.",
      };
    default:
      return unexpectedChange("resume");
  }
}

function notManagedAnymore(name: string): Text {
  return {
    title: `Tepu does not manage ${name}.`,
    next: "Nothing was changed, and there are no actions for it here.",
  };
}

function unexpectedChange(action: string): Text {
  return {
    title: `Something unexpected happened during the ${action}.`,
    next: <>Reload the page to see the current state, and look at the log of Tepu. <ReloadButton>Reload</ReloadButton></>,
  };
}

function SiteLink({ name }: { name: string }) {
  return <Link href={`/sites/${encodeURIComponent(name)}`}>the page of the site</Link>;
}

function ReloadButton({ children }: { children: ReactNode }) {
  return (
    <Button variant="outline" size="sm" className="mt-2 flex" onClick={() => window.location.reload()}>
      {children}
    </Button>
  );
}
