"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

export function useUserAuth() {
  const router = useRouter();

  useEffect(() => {
    if (!localStorage.getItem("token")) {
      router.replace("/login");
    }
  }, [router]);
}

export function useAdminAuth() {
  const router = useRouter();

  useEffect(() => {
    if (
      !localStorage.getItem("token") ||
      localStorage.getItem("role") !== "admin"
    ) {
      router.replace("/admin/login");
    }
  }, [router]);
}
