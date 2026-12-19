"use client";

import {
  BarChart3,
  BookOpen,
  ExternalLink,
  Footprints,
  LibraryBig,
  LogOut,
  Users,
} from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import BrandLogo from "@/components/BrandLogo";
import ThemeToggle from "@/components/ThemeToggle";
import { logoutSession } from "@/lib/api";
import ModalConfirmation, { openModal } from "./Modal";

const navigations = [
  { title: "Dashboard", to: "/admin", icon: BarChart3, exact: true },
  { title: "Mahasiswa", to: "/admin/user", icon: Users, exact: false },
  { title: "Milestone Steps", to: "/admin/step", icon: Footprints, exact: false },
  { title: "Video Tutorial", to: "/admin/tutorial", icon: BookOpen, exact: false },
  {
    title: "Referensi Belajar",
    to: "/admin/tutorial-tambahan",
    icon: LibraryBig,
    exact: false,
  },
];

export default function AdminSidebar() {
  const pathname = usePathname();
  const router = useRouter();

  const handleLogout = async () => {
    await logoutSession();
    router.push("/admin/login");
  };

  const closeMobileDrawer = () => {
    const toggle = document.getElementById(
      "admin-drawer"
    ) as HTMLInputElement | null;
    if (toggle) toggle.checked = false;
  };

  return (
    <aside className="w-68 min-h-full bg-base-200 border-r border-base-300 flex flex-col">
      <div className="h-16 px-4 border-b border-base-300 flex items-center justify-between">
        <Link href="/admin" onClick={closeMobileDrawer}>
          <BrandLogo size="sm" suffix="Admin" />
        </Link>
        <ThemeToggle />
      </div>

      <div className="p-3 flex-1 overflow-y-auto">
        <p className="px-3 pb-2 text-[11px] font-mono uppercase tracking-wider text-base-content/50">
          Manajemen Platform
        </p>
        <ul className="menu w-full gap-1 p-0">
          {navigations.map((item) => {
            const Icon = item.icon;
            const active = item.exact
              ? pathname === item.to
              : pathname === item.to || pathname.startsWith(`${item.to}/`);
            return (
              <li key={item.to}>
                <Link
                  href={item.to}
                  onClick={closeMobileDrawer}
                  className={`gap-3 py-2.5 font-medium ${
                    active ? "menu-active" : ""
                  }`}
                >
                  <Icon className="size-4 shrink-0" />
                  <span>{item.title}</span>
                </Link>
              </li>
            );
          })}
        </ul>
      </div>

      <div className="p-3 border-t border-base-300 space-y-1">
        <Link
          href="/"
          className="btn btn-ghost btn-sm btn-block justify-start gap-2.5 text-base-content/75"
        >
          <ExternalLink className="size-4" />
          Lihat Landing Page
        </Link>
        <button
          type="button"
          onClick={() => openModal("admin-logout-modal")}
          className="btn btn-ghost btn-sm btn-block justify-start gap-2.5 text-error"
        >
          <LogOut className="size-4" />
          Keluar Admin
        </button>
      </div>

      <ModalConfirmation
        id="admin-logout-modal"
        title="Keluar dari Admin Console?"
        message="Sesi administrator akan diakhiri dan kamu akan diarahkan ke halaman login admin."
        confirmLabel="Ya, Keluar"
        clickAction={handleLogout}
      />
    </aside>
  );
}
