// Values that pass through the interface. Browser components also use them, so
// this file does not import `server-only`.

export type Step = {
  name: string;
  done: boolean;
};

export type Site = {
  name: string;
  status: "ready" | "incomplete";
  steps: Step[];
  url?: string; // only when the site is ready
};

export type TepuError =
  | { kind: "invalid"; message: string } // the text from Go
  | { kind: "step-failed"; step: string }
  | {
      kind:
        | "not-found"
        | "already-ready"
        | "already-incomplete"
        | "not-managed"
        | "state-unknown"
        | "result-unknown"
        | "unavailable"
        | "unexpected";
    };

export type Failure = { ok: false; error: TepuError };

export type Result<T> = { ok: true; value: T } | Failure;
