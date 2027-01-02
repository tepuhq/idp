import type { Metadata } from "next";
import "./globals.css";
import { Geist } from "next/font/google";
import Link from "next/link";
import { cn } from "@/lib/utils";

const geist = Geist({ subsets: ["latin"], variable: "--font-sans" });

export const metadata: Metadata = {
  title: "Tepu",
  description: "Create and manage static sites.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={cn("font-sans", geist.variable)}>
      <body>
        <header className="border-b">
          <div className="mx-auto max-w-xl px-4 py-3">
            <Link href="/" className="font-semibold">
              Tepu
            </Link>
          </div>
        </header>
        <main className="mx-auto flex max-w-xl flex-col gap-6 px-4 py-8">{children}</main>
      </body>
    </html>
  );
}
