"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { createSite, deleteSite, resumeSite } from "@/lib/tepu";
import type { Result, TepuError } from "@/lib/tepu-types";

export type CreateState = { error?: TepuError; name: string; title: string };

export async function createSiteAction(
  _previous: CreateState,
  formData: FormData,
): Promise<CreateState> {
  const name = String(formData.get("name") ?? "");
  const title = String(formData.get("title") ?? "");

  const result = await createSite(name, title);
  if (!result.ok) return { error: result.error, name, title };

  // redirect works by throwing, so it must stay outside try/catch.
  redirect(`/sites/${encodeURIComponent(result.value.name)}`);
}

// Without refresh: the page would read a missing site, and lose the message
// that it was deleted.
export async function deleteSiteAction(name: string): Promise<Result<undefined>> {
  return deleteSite(name);
}

export type ResumeState = { error?: TepuError; title: string };

export async function resumeSiteAction(name: string, title: string): Promise<ResumeState> {
  const result = await resumeSite(name, title);

  // Read the site again only when Tepu answered about it. After the other
  // errors, the page could become an error and lose the typed title.
  if (result.ok || result.error.kind === "already-ready" || result.error.kind === "step-failed") {
    refresh();
  }
  return { error: result.ok ? undefined : result.error, title };
}
