"use client";

import { ArrowRight, Menu, X } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import BrandLogo from "@/components/BrandLogo";
import ThemeToggle from "@/components/ThemeToggle";

const navLinks = [
  { href: "#why-us", label: "Keunggulan" },
  { href: "#pricing", label: "Harga" },
  { href: "#how-to-order", label: "Cara Order" },
  { href: "#expertise", label: "Teknologi" },
  { href: "#contact", label: "Kontak" },
];

export default function Navbar() {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <header className="sticky top-0 z-40 glass-surface border-b border-base-300/80">
      <nav
        aria-label="Navigasi utama"
        className="container mx-auto navbar px-4 lg:px-8 min-h-16"
      >
        <div className="navbar-start">
          <Link href="/" className="btn btn-ghost px-2 hover:bg-transparent">
            <BrandLogo size="md" />
          </Link>
        </div>

        <div className="navbar-center hidden md:flex">
          <ul className="menu menu-horizontal gap-1 px-1 text-sm font-medium">
            {navLinks.map((item) => (
              <li key={item.href}>
                <a
                  href={item.href}
                  className="text-base-content/75 hover:text-base-content"
                >
                  {item.label}
                </a>
              </li>
            ))}
          </ul>
        </div>

        <div className="navbar-end gap-2">
          <ThemeToggle />
          <Link
            href="/login"
            className="btn btn-primary btn-sm hidden md:inline-flex gap-1.5"
          >
            Masuk Dashboard
            <ArrowRight className="size-3.5" />
          </Link>
          <button
            type="button"
            aria-label={isOpen ? "Tutup menu" : "Buka menu"}
            aria-expanded={isOpen}
            onClick={() => setIsOpen((prev) => !prev)}
            className="btn btn-ghost btn-square btn-sm md:hidden"
          >
            {isOpen ? <X className="size-5" /> : <Menu className="size-5" />}
          </button>
        </div>
      </nav>

      {isOpen && (
        <div className="md:hidden border-t border-base-300 bg-base-200 px-4 py-4">
          <ul className="menu w-full gap-1 p-0">
            {navLinks.map((item) => (
              <li key={item.href}>
                <a href={item.href} onClick={() => setIsOpen(false)}>
                  {item.label}
                </a>
              </li>
            ))}
          </ul>
          <div className="mt-3 pt-3 border-t border-base-300">
            <Link
              href="/login"
              onClick={() => setIsOpen(false)}
              className="btn btn-primary btn-block btn-sm gap-1.5"
            >
              Masuk Dashboard
              <ArrowRight className="size-3.5" />
            </Link>
          </div>
        </div>
      )}
    </header>
  );
}
