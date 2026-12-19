"use client";

import { BookOpen, House, LogOut } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useRef } from "react";
import BrandLogo from "@/components/BrandLogo";
import ThemeToggle from "@/components/ThemeToggle";
import { logoutSession } from "@/lib/api";

const navItems = [
  { href: "/home", label: "Progress", icon: House },
  { href: "/learn", label: "Belajar", icon: BookOpen },
];

export default function LearningNavbar() {
  const pathname = usePathname();
  const router = useRouter();
  const modalRef = useRef<HTMLDialogElement>(null);

  const openLogoutModal = () => {
    modalRef.current?.showModal();
  };

  const handleLogout = async () => {
    modalRef.current?.close();
    await logoutSession();
    router.push("/login");
  };

  return (
    <>
      <header className="sticky top-0 z-40 glass-surface border-b border-base-300/80">
        <nav
          aria-label="Navigasi ruang belajar"
          className="container mx-auto navbar px-4 lg:px-8 min-h-16"
        >
          <div className="navbar-start">
            <Link href="/home" className="btn btn-ghost px-2 hover:bg-transparent">
              <BrandLogo size="sm" suffix="Learn" />
            </Link>
          </div>

          <div className="navbar-center hidden md:flex">
            <ul className="menu menu-horizontal gap-1 p-1 bg-base-200 rounded-box border border-base-300">
              {navItems.map((item) => {
                const Icon = item.icon;
                const active =
                  pathname === item.href ||
                  (item.href === "/learn" && pathname.startsWith("/watch"));
                return (
                  <li key={item.href}>
                    <Link
                      href={item.href}
                      className={`gap-2 text-sm font-medium ${
                        active ? "menu-active" : ""
                      }`}
                    >
                      <Icon className="size-4" />
                      {item.label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>

          <div className="navbar-end gap-2">
            <ThemeToggle />
            <button
              type="button"
              onClick={openLogoutModal}
              className="btn btn-ghost btn-sm gap-1.5 text-error hidden md:inline-flex"
            >
              <LogOut className="size-4" />
              Keluar
            </button>
          </div>
        </nav>
      </header>

      <nav
        aria-label="Navigasi bawah mobile"
        className="dock dock-md bg-base-200/95 backdrop-blur-md border-t border-base-300 md:hidden z-40"
      >
        {navItems.map((item) => {
          const Icon = item.icon;
          const active =
            pathname === item.href ||
            (item.href === "/learn" && pathname.startsWith("/watch"));
          return (
            <Link
              key={item.href}
              href={item.href}
              className={active ? "dock-active text-primary" : ""}
            >
              <Icon className="size-5" />
              <span className="dock-label">{item.label}</span>
            </Link>
          );
        })}
        <button
          type="button"
          onClick={openLogoutModal}
          className="text-error/90"
        >
          <LogOut className="size-5" />
          <span className="dock-label">Keluar</span>
        </button>
      </nav>

      <dialog ref={modalRef} className="modal modal-bottom sm:modal-middle">
        <div className="modal-box border border-base-300">
          <h3 className="font-bold text-lg">Keluar dari Ruang Belajar?</h3>
          <p className="py-3 text-sm text-base-content/75">
            Kamu perlu login kembali menggunakan akun Krakit untuk mengakses
            progress dan video tutorial.
          </p>
          <div className="modal-action">
            <form method="dialog">
              <button className="btn btn-ghost">Batal</button>
            </form>
            <button
              type="button"
              onClick={handleLogout}
              className="btn btn-error"
            >
              Ya, Keluar
            </button>
          </div>
        </div>
        <form method="dialog" className="modal-backdrop">
          <button>tutup</button>
        </form>
      </dialog>
    </>
  );
}
