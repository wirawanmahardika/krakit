"use client";

import { AlertTriangle, RotateCcw } from "lucide-react";
import Link from "next/link";

export default function LearningError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <div className="container mx-auto px-4 lg:px-8 py-16 flex items-center justify-center">
      <div className="card bg-base-200 border border-base-300 shadow-lg max-w-md w-full">
        <div className="card-body items-center text-center gap-4">
          <div className="p-3 rounded-2xl bg-error/15 text-error">
            <AlertTriangle className="size-8" />
          </div>
          <h2 className="card-title text-xl">Gagal Memuat Ruang Belajar</h2>
          <p className="text-sm text-base-content/70">
            {error.message ||
              "Terjadi gangguan saat memuat halaman. Silakan coba lagi."}
          </p>
          <div className="card-actions w-full flex-col sm:flex-row justify-center mt-2">
            <button type="button" onClick={reset} className="btn btn-primary gap-2">
              <RotateCcw className="size-4" />
              Coba Lagi
            </button>
            <Link href="/home" className="btn btn-ghost">
              Kembali ke Progress
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
