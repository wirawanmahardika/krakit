import type { Metadata, Viewport } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import ToastProvider from "@/components/ToastProvider";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
  display: "swap",
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
  display: "swap",
});

export const viewport: Viewport = {
  viewportFit: "cover",
  themeColor: [
    { media: "(prefers-color-scheme: dark)", color: "#0F172A" },
    { media: "(prefers-color-scheme: light)", color: "#F8FAFC" },
  ],
};

export const metadata: Metadata = {
  metadataBase: new URL(
    process.env.NEXT_PUBLIC_APP_URL || "http://localhost:4000"
  ),
  title: {
    default: "Krakit — Rakit Project IT Sambil Belajar",
    template: "%s | Krakit",
  },
  description:
    "Platform pengerjaan dan pembelajaran project IT berbasis project-based learning untuk mahasiswa. Pantau progress, tonton video tutorial khusus, dan kuasai teknologinya.",
  icons: {
    icon: "/icon.svg",
  },
  openGraph: {
    title: "Krakit — Rakit Project IT Sambil Belajar",
    description:
      "Selesaikan tugas & project IT sambil memahami cara kerjanya bersama Krakit.",
    images: [{ url: "/og-image.jpg", width: 1200, height: 630, alt: "Krakit" }],
    locale: "id_ID",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
    title: "Krakit — Rakit Project IT Sambil Belajar",
    description:
      "Selesaikan tugas & project IT sambil memahami cara kerjanya bersama Krakit.",
    images: ["/og-image.jpg"],
  },
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="id"
      data-theme="krakit-dark"
      className={`${geistSans.variable} ${geistMono.variable} h-full scroll-smooth antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <ToastProvider />
        {children}
      </body>
    </html>
  );
}
