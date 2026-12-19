import Link from "next/link";
import BrandLogo from "@/components/BrandLogo";

export default function Footer() {
  return (
    <footer className="bg-base-200 border-t border-base-300 mt-auto">
      <div className="container mx-auto px-4 lg:px-8 py-10 flex flex-col md:flex-row items-center justify-between gap-6">
        <div className="flex flex-col items-center md:items-start gap-2">
          <BrandLogo size="sm" />
          <p className="text-xs text-base-content/65">
            Rakit Project IT Sambil Belajar. Build. Track. Understand.
          </p>
        </div>

        <nav className="flex flex-wrap items-center justify-center gap-5 text-sm text-base-content/75">
          <a href="#why-us" className="link link-hover">
            Keunggulan
          </a>
          <a href="#pricing" className="link link-hover">
            Harga
          </a>
          <a href="#how-to-order" className="link link-hover">
            Cara Order
          </a>
          <a href="#expertise" className="link link-hover">
            Teknologi
          </a>
          <Link href="/login" className="link link-hover text-primary font-medium">
            Masuk
          </Link>
        </nav>

        <p className="text-xs text-base-content/60">
          © 2026 Krakit. All Rights Reserved.
        </p>
      </div>
    </footer>
  );
}
