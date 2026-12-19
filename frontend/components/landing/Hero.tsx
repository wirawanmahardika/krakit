import {
  ArrowRight,
  CheckCircle2,
  PlayCircle,
  Sparkles,
  Terminal,
} from "lucide-react";
import Link from "next/link";

const previewSteps = [
  { name: "Setup Arsitektur & Database", done: true, videos: 2 },
  { name: "Autentikasi JWT & Role Guard", done: true, videos: 3 },
  { name: "CRUD Modul Utama & Validasi", done: true, videos: 4 },
  { name: "Integrasi UI & Deployment", done: false, videos: 2 },
];

export default function Hero() {
  return (
    <section className="relative overflow-hidden bg-hero-glow">
      <div className="absolute inset-0 bg-grid-pattern opacity-60 pointer-events-none" />

      <div className="container mx-auto px-4 lg:px-8 py-16 lg:py-24 relative z-10">
        <div className="grid lg:grid-cols-12 gap-12 items-center">
          <div className="lg:col-span-7 flex flex-col items-start gap-6">
            <div className="badge badge-primary badge-soft gap-2 py-3 px-3.5 font-medium">
              <Sparkles className="size-3.5" />
              Project-Based Learning untuk Mahasiswa IT
            </div>

            <h1 className="text-4xl sm:text-5xl lg:text-6xl font-extrabold tracking-tight leading-[1.1]">
              Rakit Project IT{" "}
              <span className="bg-linear-to-r from-primary via-secondary to-accent bg-clip-text text-transparent">
                Sambil Paham
              </span>{" "}
              Cara Kerjanya.
            </h1>

            <p className="text-base sm:text-lg text-base-content/75 max-w-2xl leading-relaxed">
              Krakit mendampingi tugas dan project IT-mu dari nol sampai siap
              presentasi. Pantau setiap milestone secara transparan, pelajari
              video tutorial khusus project-mu, dan kuasai teknologinya tanpa
              bingung saat ditanya dosen.
            </p>

            <div className="flex flex-wrap items-center gap-3 pt-1">
              <a href="#pricing" className="btn btn-primary btn-lg gap-2">
                Lihat Paket & Harga
                <ArrowRight className="size-4" />
              </a>
              <Link href="/login" className="btn btn-outline btn-lg gap-2">
                <PlayCircle className="size-4" />
                Akses Ruang Belajar
              </Link>
            </div>

            <div className="grid grid-cols-3 gap-4 sm:gap-8 pt-4 border-t border-base-300/70 w-full max-w-lg">
              <div>
                <p className="text-2xl font-bold text-base-content">100%</p>
                <p className="text-xs text-base-content/65">
                  Video Khusus Project
                </p>
              </div>
              <div>
                <p className="text-2xl font-bold text-accent">Real-time</p>
                <p className="text-xs text-base-content/65">
                  Tracking Milestone
                </p>
              </div>
              <div>
                <p className="text-2xl font-bold text-success">11+ Stack</p>
                <p className="text-xs text-base-content/65">
                  Teknologi Modern
                </p>
              </div>
            </div>
          </div>

          <div className="lg:col-span-5">
            <div className="card bg-base-200/90 border border-base-300 shadow-2xl">
              <div className="card-body p-5 sm:p-6 gap-5">
                <div className="flex items-center justify-between border-b border-base-300 pb-4">
                  <div className="flex items-center gap-2.5">
                    <div className="p-2 rounded-xl bg-primary/15 text-primary">
                      <Terminal className="size-4" />
                    </div>
                    <div>
                      <p className="font-semibold text-sm">
                        Dashboard Progress Mahasiswa
                      </p>
                      <p className="text-xs text-base-content/60 font-mono">
                        Build. Track. Understand.
                      </p>
                    </div>
                  </div>
                  <div
                    className="radial-progress text-accent text-xs font-bold"
                    style={
                      {
                        "--value": 75,
                        "--size": "3rem",
                        "--thickness": "4px",
                      } as React.CSSProperties
                    }
                    aria-valuenow={75}
                    role="progressbar"
                  >
                    75%
                  </div>
                </div>

                <ul className="space-y-2.5">
                  {previewSteps.map((step) => (
                    <li
                      key={step.name}
                      className="flex items-center justify-between gap-3 p-3 rounded-xl bg-base-100 border border-base-300/70"
                    >
                      <div className="flex items-center gap-2.5 min-w-0">
                        <CheckCircle2
                          className={`size-4 shrink-0 ${
                            step.done
                              ? "text-success"
                              : "text-base-content/30"
                          }`}
                        />
                        <span className="text-sm font-medium truncate">
                          {step.name}
                        </span>
                      </div>
                      <span
                        className={`badge badge-sm shrink-0 ${
                          step.done ? "badge-success badge-soft" : "badge-warning badge-soft"
                        }`}
                      >
                        {step.videos} video
                      </span>
                    </li>
                  ))}
                </ul>

                <div className="flex items-center justify-between text-xs text-base-content/65 pt-1">
                  <span>Dilengkapi referensi dokumentasi resmi</span>
                  <span className="font-mono text-primary font-semibold">
                    Live Preview
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
