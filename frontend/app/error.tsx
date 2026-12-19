"use client";

import { AlertTriangle, RotateCcw } from "lucide-react";
import Link from "next/link";

export default function GlobalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <main className="min-h-screen flex items-center justify-center p-6 bg-hero-glow">
      <div className="card bg-base-200 border border-base-300 shadow-xl max-w-md w-full">
        <div className="card-body items-center text-center gap-4">
          <div className="p-3 rounded-2xl bg-error/15 text-error">
            <AlertTriangle className="size-8" />
          </div>
          <h1 className="card-title text-2xl">Terjadi Gangguan</h1>
          <p className="text-sm text-base-content/70">
            {error.message || "Halaman gagal dimuat. Silakan coba muat ulang."}
          </p>
          <div className="card-actions w-full flex-col sm:flex-row justify-center mt-2">
            <button onClick={reset} className="btn btn-primary gap-2">
              <RotateCcw className="size-4" />
              Coba Lagi
            </button>
            <Link href="/" className="btn btn-ghost">
              Kembali ke Beranda
            </Link>
          </div>
        </div>
      </div>
    </main>
  );
}
