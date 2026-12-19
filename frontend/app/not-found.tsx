import { ArrowLeft, Compass } from "lucide-react";
import Link from "next/link";
import BrandLogo from "@/components/BrandLogo";

export default function NotFound() {
  return (
    <main className="min-h-screen flex flex-col items-center justify-center p-6 bg-hero-glow">
      <Link href="/" className="mb-8">
        <BrandLogo size="lg" />
      </Link>
      <div className="card bg-base-200 border border-base-300 shadow-xl max-w-md w-full">
        <div className="card-body items-center text-center gap-3">
          <div className="p-3 rounded-2xl bg-primary/15 text-primary">
            <Compass className="size-8" />
          </div>
          <span className="badge badge-outline badge-primary font-mono">404</span>
          <h1 className="card-title text-2xl">Halaman Tidak Ditemukan</h1>
          <p className="text-sm text-base-content/70">
            Halaman yang kamu cari mungkin sudah dipindahkan atau belum tersedia.
          </p>
          <div className="card-actions mt-3">
            <Link href="/" className="btn btn-primary gap-2">
              <ArrowLeft className="size-4" />
              Kembali ke Beranda
            </Link>
          </div>
        </div>
      </div>
    </main>
  );
}
