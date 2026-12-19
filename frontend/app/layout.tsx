import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import ToastProvider from "@/components/ToastProvider";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Krakit — Rakit Project IT Sambil Belajar",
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
      data-theme="dark"
      className={`${geistSans.variable} ${geistMono.variable} h-full scroll-smooth antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <ToastProvider />
        {children}
      </body>
    </html>
  );
}
