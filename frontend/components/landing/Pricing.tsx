"use client";

import { ArrowUpRight, CheckCircle2, Sparkles } from "lucide-react";
import directToWA from "@/lib/directToWa";

type PricingTier = {
  title: string;
  subtitle: string;
  price: string;
  popular?: boolean;
  message: string;
  features: string[];
};

const tiers: PricingTier[] = [
  {
    title: "Landing Page",
    subtitle: "Cocok untuk profil bisnis, portofolio, atau tugas web statis.",
    price: "30k - 100k",
    message:
      "Halo Krakit, saya ingin order project dan belajar di paket landing page",
    features: [
      "Desain responsif mobile & desktop",
      "Struktur komponen rapi & modern",
      "Video penjelasan struktur kode",
      "Tracking progress di dashboard",
    ],
  },
  {
    title: "Monolith App",
    subtitle: "Aplikasi fullstack dinamis dengan database dan alur CRUD lengkap.",
    price: "100k - 300k",
    popular: true,
    message:
      "Halo Krakit, saya ingin order project dan belajar di paket monolith app",
    features: [
      "Fullstack + database relasional",
      "Autentikasi & fitur inti sesuai brief",
      "Video tutorial per milestone pengerjaan",
      "Rekomendasi referensi belajar terkurasi",
      "Panduan setup & jalankan lokal",
    ],
  },
  {
    title: "Monolith App + Admin Panel",
    subtitle: "Solusi lengkap untuk tugas besar, proyek akhir, atau sistem informasi.",
    price: "200k - 500k",
    message:
      "Halo Krakit, saya ingin order project dan belajar di paket monolith app + admin panel",
    features: [
      "Semua fitur paket Monolith App",
      "Dashboard admin & manajemen data",
      "Role-based access control (User & Admin)",
      "Video walkthrough arsitektur mendalam",
      "Dukungan konsultasi sebelum presentasi",
    ],
  },
];

export default function Pricing() {
  return (
    <section id="pricing" className="py-20 lg:py-28 bg-base-200/60 border-y border-base-300/70">
      <div className="container mx-auto px-4 lg:px-8">
        <div className="text-center max-w-2xl mx-auto mb-14 space-y-3">
          <span className="badge badge-outline badge-primary font-mono text-xs">
            ESTIMASI HARGA
          </span>
          <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
            Transparan & Sesuai Skala Project
          </h2>
          <p className="text-base-content/75">
            Harga fleksibel mengikuti kompleksitas fitur dan tenggat waktu.
            Diskusikan kebutuhanmu dulu secara gratis via WhatsApp.
          </p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 items-stretch">
          {tiers.map((tier) => (
            <div
              key={tier.title}
              className={`card bg-base-100 border transition-transform hover:-translate-y-1 ${
                tier.popular
                  ? "border-primary shadow-xl ring-1 ring-primary/30"
                  : "border-base-300 shadow-sm"
              }`}
            >
              <div className="card-body gap-5">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <h3 className="text-xl font-bold">{tier.title}</h3>
                    <p className="text-xs text-base-content/65 mt-1">
                      {tier.subtitle}
                    </p>
                  </div>
                  {tier.popular && (
                    <span className="badge badge-primary badge-sm gap-1 shrink-0">
                      <Sparkles className="size-3" />
                      Populer
                    </span>
                  )}
                </div>

                <div className="py-2 border-y border-base-300/80">
                  <span className="text-xs text-base-content/60 block">
                    Mulai dari
                  </span>
                  <span className="text-3xl font-extrabold tracking-tight">
                    Rp {tier.price}
                  </span>
                </div>

                <ul className="space-y-2.5 flex-1">
                  {tier.features.map((feat) => (
                    <li
                      key={feat}
                      className="flex items-start gap-2.5 text-sm text-base-content/85"
                    >
                      <CheckCircle2 className="size-4 text-success shrink-0 mt-0.5" />
                      <span>{feat}</span>
                    </li>
                  ))}
                </ul>

                <button
                  type="button"
                  onClick={() => directToWA(tier.message)}
                  className={`btn btn-block gap-1.5 mt-2 ${
                    tier.popular ? "btn-primary" : "btn-outline"
                  }`}
                >
                  Konsultasi & Order
                  <ArrowUpRight className="size-4" />
                </button>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
