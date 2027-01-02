// The only module that calls the Go API. Expected errors are returned, never
// thrown. See specs/001-static-site-ui/contracts/api-module.md.
import "server-only";

import type { Failure, Result, Site, TepuError } from "./tepu-types.ts";

// Time limit of each operation, including both requests of createSite.
const TIMEOUT_MS = 30_000;

type Options = { timeoutMs?: number }; // the tests reduce the limit

export async function getSite(name: string, options?: Options): Promise<Result<Site>> {
  return sendGet("getSite", name, timeLimit(options));
}

// Unlike the POST of the API, this never resumes an incomplete site: it reads
// the site first, and creates only what does not exist.
export async function createSite(
  name: string,
  title: string,
  options?: Options,
): Promise<Result<Site>> {
  const signal = timeLimit(options);

  // These names cannot be part of an address. Go refuses them in the POST.
  if (name !== "" && name !== "." && name !== "..") {
    const current = await sendGet("createSite", name, signal);
    if (current.ok) {
      return fail({
        kind: current.value.status === "ready" ? "already-ready" : "already-incomplete",
      });
    }
    if (current.error.kind !== "not-found") return current;
  }
  return sendPost("createSite", name, title, signal);
}

export async function resumeSite(
  name: string,
  title: string,
  options?: Options,
): Promise<Result<Site>> {
  return sendPost("resumeSite", name, title, timeLimit(options));
}

export async function deleteSite(name: string, options?: Options): Promise<Result<undefined>> {
  const answer = await send("deleteSite", name, sitePath(name), {
    method: "DELETE",
    signal: timeLimit(options),
  });
  if (!answer.ok) return answer;
  if (answer.value.status !== 204) return unexpected("deleteSite", name, answer.value);
  return { ok: true, value: undefined };
}

function timeLimit({ timeoutMs = TIMEOUT_MS }: Options = {}) {
  return AbortSignal.timeout(timeoutMs);
}

function sitePath(name: string) {
  return `/sites/${encodeURIComponent(name)}`;
}

async function sendGet(operation: string, name: string, signal: AbortSignal) {
  return readSite(operation, name, await send(operation, name, sitePath(name), { signal }));
}

async function sendPost(operation: string, name: string, title: string, signal: AbortSignal) {
  const answer = await send(operation, name, "/sites", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, title }),
    signal,
  });
  return readSite(operation, name, answer);
}

type Answer = { status: number; text: string; json: unknown };

// Sends one request, and converts every failure to a TepuError.
async function send(
  operation: string,
  name: string,
  path: string,
  init: RequestInit & { signal: AbortSignal },
): Promise<Result<Answer>> {
  const baseUrl = process.env.TEPU_API_URL;
  if (!baseUrl) {
    logFailure(operation, name, new Error("TEPU_API_URL is not set"));
    return fail({ kind: "unavailable" });
  }

  // With the limit already reached, fetch sends nothing.
  const changes = init.method !== undefined && !init.signal.aborted;
  const unknown: TepuError = { kind: changes ? "result-unknown" : "state-unknown" };

  let status: number;
  let text: string;
  try {
    const response = await fetch(baseUrl + path, init);
    status = response.status;
    text = await response.text();
  } catch (error) {
    logFailure(operation, name, error);
    return fail(isRefused(error) ? { kind: "unavailable" } : unknown);
  }

  const answer = { status, text, json: parseJson(text) };
  if (status >= 200 && status < 300) return { ok: true, value: answer };

  // Only the code says what happened. A wrong route also answers 404.
  const { code, message, step } = readErrorBody(answer.json);
  switch (code) {
    case "invalid_request":
      if (typeof message !== "string") break;
      return fail({ kind: "invalid", message });
    case "not_found":
      return fail({ kind: "not-found" });
    case "already_exists":
      return fail({ kind: "already-ready" });
    case "not_managed":
      return fail({ kind: "not-managed" });
    case "step_failed":
      if (typeof step !== "string") break;
      logFailure(operation, name, answer);
      // Go also reads the state after the last step of a change.
      return fail(step === "inspect" ? unknown : { kind: "step-failed", step });
  }
  return unexpected(operation, name, answer);
}

function readSite(operation: string, name: string, answer: Result<Answer>): Result<Site> {
  if (!answer.ok) return answer;
  if (!isSite(answer.value.json)) return unexpected(operation, name, answer.value);
  return { ok: true, value: answer.value.json };
}

function fail(error: TepuError): Failure {
  return { ok: false, error };
}

function unexpected(operation: string, name: string, answer: Answer): Failure {
  logFailure(operation, name, answer);
  return fail({ kind: "unexpected" });
}

function logFailure(operation: string, name: string, cause: unknown) {
  console.error(`${operation} ${JSON.stringify(name)} failed:`, cause);
}

function isRefused(error: unknown) {
  const cause = error instanceof Error ? error.cause : undefined;
  return isObject(cause) && cause.code === "ECONNREFUSED";
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

function readErrorBody(json: unknown): Record<string, unknown> {
  return isObject(json) && isObject(json.error) ? json.error : {};
}

function isSite(json: unknown): json is Site {
  return (
    isObject(json) &&
    typeof json.name === "string" &&
    (json.status === "ready" || json.status === "incomplete") &&
    (json.url === undefined || typeof json.url === "string") &&
    Array.isArray(json.steps) &&
    json.steps.every(
      (step) => isObject(step) && typeof step.name === "string" && typeof step.done === "boolean",
    )
  );
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}
