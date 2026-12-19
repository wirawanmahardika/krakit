"use client";

import { Menu } from "lucide-react";
import { type ReactNode, Suspense } from "react";
import BrandLogo from "@/components/BrandLogo";
import AdminSidebar from "@/components/admin/Sidebar";
import ThemeToggle from "@/components/ThemeToggle";
import { useAdminAuth } from "@/hooks/useAuth";

export default function AdminPanelLayout({
  children,
}: {
  children: ReactNode;
}) {
  useAdminAuth();

  return (
    <div className="drawer lg:drawer-open min-h-screen bg-base-100">
      <input id="admin-drawer" type="checkbox" className="drawer-toggle" />

      <div className="drawer-content flex flex-col min-w-0">
        <header className="navbar bg-base-200 border-b border-base-300 lg:hidden px-3 sticky top-0 z-30">
          <div className="navbar-start">
            <label
              htmlFor="admin-drawer"
              aria-label="Buka menu navigasi"
              className="btn btn-ghost btn-square btn-sm drawer-button"
            >
              <Menu className="size-5" />
            </label>
          </div>
          <div className="navbar-center">
            <BrandLogo size="sm" suffix="Admin" />
          </div>
          <div className="navbar-end">
            <ThemeToggle />
          </div>
        </header>

        <main className="flex-1 p-5 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto">
          <Suspense
            fallback={
              <div className="space-y-6">
                <div className="skeleton h-10 w-48" />
                <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
                  {Array.from({ length: 4 }).map((_, i) => (
                    <div key={i} className="skeleton h-28 rounded-box" />
                  ))}
                </div>
              </div>
            }
          >
            {children}
          </Suspense>
        </main>
      </div>

      <div className="drawer-side z-40">
        <label
          htmlFor="admin-drawer"
          aria-label="Tutup menu navigasi"
          className="drawer-overlay"
        />
        <Suspense
          fallback={
            <aside className="w-68 min-h-full bg-base-200 border-r border-base-300" />
          }
        >
          <AdminSidebar />
        </Suspense>
      </div>
    </div>
  );
}
