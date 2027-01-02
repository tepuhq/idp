"use client";

import { useLayoutEffect, useState } from "react";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";

export function DeleteSite({
  name,
  disabled,
  pending,
  onDelete,
}: {
  name: string;
  disabled: boolean;
  pending: boolean;
  onDelete: () => void;
}) {
  const [open, setOpen] = useState(false);

  // Next.js keeps the state of a page that was left. Going back must not find
  // the dialog open.
  useLayoutEffect(() => () => setOpen(false), []);

  return (
    <div className="flex flex-col gap-2">
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogTrigger
          render={<Button variant="destructive" focusableWhenDisabled className="self-start" />}
          disabled={disabled}
        >
          {pending && <Spinner aria-hidden />}
          {pending ? "Deleting…" : "Delete site"}
        </AlertDialogTrigger>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle className="wrap-anywhere">Delete the site {name}?</AlertDialogTitle>
            <AlertDialogDescription>
              The site and its published page will be deleted. This cannot be undone.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            {/* Closes before sending, so that the page shows the progress. */}
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                setOpen(false);
                onDelete();
              }}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
      <p role="status" className="text-sm text-muted-foreground">
        {pending && "The site is being deleted. This can take up to 30 seconds."}
      </p>
    </div>
  );
}
