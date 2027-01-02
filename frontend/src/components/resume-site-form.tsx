"use client";

import { useId, useState } from "react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";

export function ResumeSiteForm({
  disabled,
  pending,
  onResume,
}: {
  disabled: boolean;
  pending: boolean;
  onResume: (title: string) => void;
}) {
  // The form stays on the screen after an error, and so does the title.
  const [title, setTitle] = useState("");
  // Unique, because the hidden page that was left is still in the document.
  const id = useId();

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h2>Resume the creation</h2>
        </CardTitle>
      </CardHeader>
      <CardContent>
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            if (!disabled) onResume(title);
          }}
        >
          <Field data-disabled={disabled}>
            <FieldLabel htmlFor={id}>Title</FieldLabel>
            <Input
              id={id}
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              disabled={disabled}
              autoComplete="off"
              aria-describedby={`${id}-help`}
            />
            <FieldDescription id={`${id}-help`}>
              Used only if the page was not published yet. A published page keeps its title.
            </FieldDescription>
          </Field>
          <Button type="submit" disabled={disabled} focusableWhenDisabled className="self-start">
            {pending && <Spinner aria-hidden />}
            {pending ? "Resuming…" : "Resume"}
          </Button>
          <p role="status" className="text-sm text-muted-foreground">
            {pending && "The creation is being resumed. This can take up to 30 seconds."}
          </p>
        </form>
      </CardContent>
    </Card>
  );
}
