"use client";

import { unstable_rethrow, useRouter } from "next/navigation";
import { useActionState, useId, useRef } from "react";

import { type CreateState, createSiteAction } from "@/app/actions";
import { ErrorMessage } from "@/components/error-message";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";

// Next.js keeps the state of a page that was left. The key starts a new form in
// each visit, but not when going back in the history.
export function CreateSiteForm() {
  return <Form key={useRouter().bfcacheId} />;
}

function Form() {
  // Blocks a second submission even before React shows the pending state.
  const sending = useRef(false);
  const [state, submit, pending] = useActionState(
    async (previous: CreateState, formData: FormData): Promise<CreateState> => {
      try {
        return await createSiteAction(previous, formData);
      } catch (error) {
        unstable_rethrow(error); // the redirect after a creation
        // The Next.js server did not answer, so the site may have been created.
        console.error(error);
        return {
          error: { kind: "result-unknown" },
          name: String(formData.get("name") ?? ""),
          title: String(formData.get("title") ?? ""),
        };
      } finally {
        sending.current = false;
      }
    },
    { name: "", title: "" },
  );
  // Unique, because the hidden page that was left is still in the document.
  const id = useId();

  return (
    <form
      action={submit}
      onSubmit={(event) => {
        if (sending.current) event.preventDefault();
        sending.current = true;
      }}
      className="flex flex-col gap-4"
    >
      {state.error && !pending && (
        <ErrorMessage operation="create" error={state.error} name={state.name} />
      )}
      <FieldGroup>
        <Field data-disabled={pending}>
          <FieldLabel htmlFor={`${id}-name`}>Name</FieldLabel>
          <Input
            id={`${id}-name`}
            name="name"
            defaultValue={state.name}
            disabled={pending}
            autoComplete="off"
            aria-describedby={`${id}-name-help`}
          />
          <FieldDescription id={`${id}-name-help`}>Identifies the site and its address in Tepu.</FieldDescription>
        </Field>
        <Field data-disabled={pending}>
          <FieldLabel htmlFor={`${id}-title`}>Title</FieldLabel>
          <Input
            id={`${id}-title`}
            name="title"
            defaultValue={state.title}
            disabled={pending}
            autoComplete="off"
            aria-describedby={`${id}-title-help`}
          />
          <FieldDescription id={`${id}-title-help`}>Shown in the published page.</FieldDescription>
        </Field>
      </FieldGroup>
      <Button type="submit" disabled={pending} focusableWhenDisabled className="self-start">
        {pending && <Spinner aria-hidden />}
        {pending ? "Creating…" : "Create site"}
      </Button>
      <p role="status" className="text-sm text-muted-foreground">
        {pending && "The site is being created. This can take up to 30 seconds."}
      </p>
    </form>
  );
}
