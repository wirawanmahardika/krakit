"use client";

import { Menu } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import BrandLogo from "@/components/BrandLogo";

export default function Navbar() {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <div className="bg-base-100 w-full sticky top-0 z-50 md:border-none border-b border-gray-700">
      <nav className="container mx-auto navbar h-1/12 shrink-0 px-4 md:px-0">
        <div className="flex-1">
          <Link href="/" className="btn btn-ghost px-2">
            <BrandLogo size="md" />
          </Link>
        </div>
        <div className="hidden md:block flex-none">
          <ul className="menu menu-horizontal px-1 items-center gap-1">
            <li>
              <a href="#why-us">Why Us</a>
            </li>
            <li>
              <a href="#pricing">Pricing</a>
            </li>
            <li>
              <a href="#how-to-order">How To Order</a>
            </li>
            <li>
              <a href="#expertise">Our Expertise</a>
            </li>
            <li>
              <a href="#contact">Contact</a>
            </li>
            <li>
              <Link href="/login" className="btn btn-primary btn-sm ml-2">
                Login
              </Link>
            </li>
          </ul>
        </div>

        <button
          type="button"
          aria-label="Toggle Menu"
          onClick={() => setIsOpen((p) => !p)}
          className="px-2 py-1 rounded-md btn md:hidden block"
        >
          <Menu size={30} />
        </button>
      </nav>

      <div
        style={{ transition: "height linear .3s" }}
        className={`absolute bg-base-300 left-0 top-full right-0 z-50 overflow-hidden ${isOpen ? "h-64" : "h-0"}`}
      >
        <ul className="flex flex-col justify-around gap-y-3 h-64 p-4">
          <li>
            <a href="#why-us" onClick={() => setIsOpen(false)}>
              Why Us
            </a>
          </li>
          <li>
            <a href="#pricing" onClick={() => setIsOpen(false)}>
              Pricing
            </a>
          </li>
          <li>
            <a href="#how-to-order" onClick={() => setIsOpen(false)}>
              How To Order
            </a>
          </li>
          <li>
            <a href="#expertise" onClick={() => setIsOpen(false)}>
              Our Expertise
            </a>
          </li>
          <li>
            <a href="#contact" onClick={() => setIsOpen(false)}>
              Contact
            </a>
          </li>
          <li>
            <Link
              href="/login"
              onClick={() => setIsOpen(false)}
              className="btn btn-primary btn-sm w-fit"
            >
              Login
            </Link>
          </li>
        </ul>
      </div>
    </div>
  );
}
