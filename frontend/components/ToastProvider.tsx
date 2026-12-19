"use client";

import { AlertCircle, CheckCircle2, Info, X } from "lucide-react";
import { useSyncExternalStore } from "react";
import {
  dismissToast,
  getToastsSnapshot,
  subscribeToasts,
  type ToastItem,
} from "@/lib/toast";

const EMPTY: ToastItem[] = [];

const alertVariantClass: Record<ToastItem["variant"], string> = {
  loading: "alert-info",
  info: "alert-info",
  success: "alert-success",
  error: "alert-error",
};

export default function ToastProvider() {
  const toasts = useSyncExternalStore(
    subscribeToasts,
    getToastsSnapshot,
    () => EMPTY
  );

  if (toasts.length === 0) return null;

  return (
    <div
      className="toast toast-bottom toast-end z-50 max-w-sm"
      role="region"
      aria-label="Notifikasi"
    >
      {toasts.map((item) => (
        <div
          key={item.id}
          role="status"
          className={`alert ${alertVariantClass[item.variant]} shadow-lg text-sm`}
        >
          {item.variant === "loading" && (
            <span className="loading loading-spinner loading-sm shrink-0" />
          )}
          {item.variant === "success" && (
            <CheckCircle2 className="size-4 shrink-0" />
          )}
          {item.variant === "error" && (
            <AlertCircle className="size-4 shrink-0" />
          )}
          {item.variant === "info" && <Info className="size-4 shrink-0" />}
          <span className="wrap-break-word">{item.message}</span>
          {item.variant !== "loading" && (
            <button
              type="button"
              onClick={() => dismissToast(item.id)}
              className="btn btn-ghost btn-xs btn-circle"
              aria-label="Tutup notifikasi"
            >
              <X className="size-3.5" />
            </button>
          )}
        </div>
      ))}
    </div>
  );
}
