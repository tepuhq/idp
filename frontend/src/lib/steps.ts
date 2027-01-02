// Readable names of the steps, including the ones that only appear in errors.
const labels = new Map([
  ["bucket", "Bucket"],
  ["index", "Index page"],
  ["website", "Website hosting"],
  ["files", "Files"],
]);

// An unknown step is shown as it came, so a new one does not break the screen.
export function stepLabel(step: string) {
  return labels.get(step) ?? step;
}
