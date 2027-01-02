import { CreateSiteForm } from "@/components/create-site-form";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

// The only template. It is already selected.
const template = {
  id: "static-site",
  name: "Static site",
  description: "One HTML page with your title, published at its own address.",
};

export default function Home() {
  return (
    <>
      <h1 className="text-2xl font-semibold">Create a site</h1>
      <section aria-labelledby="template" className="flex flex-col gap-2">
        <h2 id="template" className="font-medium">
          Template
        </h2>
        <Card key={template.id} size="sm" className="ring-2 ring-primary">
          <CardHeader>
            <CardTitle>{template.name}</CardTitle>
            <CardDescription>{template.description}</CardDescription>
            <CardAction>
              <Badge>Selected</Badge>
            </CardAction>
          </CardHeader>
        </Card>
      </section>
      <section aria-labelledby="inputs" className="flex flex-col gap-2">
        <h2 id="inputs" className="font-medium">
          Your site
        </h2>
        <Card>
          <CardContent>
            <CreateSiteForm />
          </CardContent>
        </Card>
      </section>
    </>
  );
}
