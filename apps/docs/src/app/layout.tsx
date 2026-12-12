import type { Metadata } from "next";
import { Providers } from "@open-tag/ui";
import "./globals.css";
export const metadata: Metadata = {
  title: "Open Tag",
  description: "The Open Tag central platform",
};
export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
