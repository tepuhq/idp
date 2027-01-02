import { connection } from "next/server";
import { Suspense } from "react";

import { ErrorMessage } from "@/components/error-message";
import { SiteView } from "@/components/site-view";
import { Spinner } from "@/components/ui/spinner";
import { getSite } from "@/lib/tepu";

type Props = PageProps<"/sites/[name]">;

export default function SitePage({ params }: Props) {
  return (
    <Suspense fallback={<Loading />}>
      <CurrentSite params={params} />
    </Suspense>
  );
}

// Inside <Suspense>, because the state is read in every request, never cached.
async function CurrentSite({ params }: Pick<Props, "params">) {
  // Without this, Next.js also reads the site while prerendering the address,
  // and the interrupted read appears in the log as a failure.
  await connection();
  const name = decodeName((await params).name);
  const result = await getSite(name);

  if (result.ok) return <SiteView site={result.value} />;
  return (
    <>
      <h1 className="text-2xl font-semibold wrap-anywhere">{name}</h1>
      <ErrorMessage operation="inspect" error={result.error} name={name} />
    </>
  );
}

// Next.js gives the name as it is in the address, still encoded.
function decodeName(name: string) {
  try {
    return decodeURIComponent(name);
  } catch {
    return name;
  }
}

function Loading() {
  return (
    <p role="status" className="flex items-center gap-2 text-muted-foreground">
      <Spinner aria-hidden />
      Reading the state of the site…
    </p>
  );
}
