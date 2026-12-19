"use client";

import { type ReactNode, Suspense } from "react";
import AdminSidebar from "@/components/admin/Sidebar";
import { useAdminAuth } from "@/hooks/useAuth";

export default function AdminPanelLayout({
  children,
}: {
  children: ReactNode;
}) {
  useAdminAuth();

  return (
    <div className="flex h-screen">
      <AdminSidebar />
      <div className="w-full p-5 overflow-y-auto">
        <Suspense fallback={null}>{children}</Suspense>
      </div>
    </div>
  );
}
