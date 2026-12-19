"use client";

import { MessageCircle, Send } from "lucide-react";
import { type FormEvent, useState } from "react";
import directToWA from "@/lib/directToWa";

const quickTemplates = [
  "Halo Krakit, saya mau konsultasi tugas web kuliah dengan deadline minggu ini.",
  "Halo Krakit, saya butuh bantuan project fullstack + admin panel untuk proyek akhir.",
  "Halo Krakit, boleh tanya estimasi biaya untuk aplikasi berbasis Next.js / Go?",
];

export default function Contact() {
  const [message, setMessage] = useState("");

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    directToWA(
      message.trim() ||
        "Halo Krakit, saya ingin berkonsultasi mengenai pembuatan project IT."
    );
  };

  return (
    <section id="contact" className="py-20 lg:py-28">
      <div className="container mx-auto px-4 lg:px-8 max-w-4xl">
        <div className="card bg-base-200 border border-base-300 shadow-xl overflow-hidden">
          <div className="card-body p-6 sm:p-10 gap-8">
            <div className="text-center space-y-2">
              <span className="badge badge-outline badge-primary font-mono text-xs">
                MULAI DISKUSI
              </span>
              <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
                Punya Ide atau Tugas Mendesak?
              </h2>
              <p className="text-sm sm:text-base text-base-content/75 max-w-xl mx-auto">
                Tulis detail singkat project-mu atau pilih template di bawah
                untuk langsung terhubung ke WhatsApp Krakit.
              </p>
            </div>

            <div className="flex flex-wrap justify-center gap-2">
              {quickTemplates.map((tpl, idx) => (
                <button
                  key={idx}
                  type="button"
                  onClick={() => setMessage(tpl)}
                  className="btn btn-xs sm:btn-sm btn-soft btn-primary"
                >
                  <MessageCircle className="size-3.5" />
                  Template #{idx + 1}
                </button>
              ))}
            </div>

            <form onSubmit={handleSubmit} className="space-y-4">
              <fieldset className="fieldset">
                <legend className="fieldset-legend text-sm">
                  Pesan / Detail Project
                </legend>
                <textarea
                  id="message"
                  name="message"
                  rows={4}
                  value={message}
                  onChange={(e) => setMessage(e.target.value)}
                  className="textarea textarea-bordered w-full bg-base-100"
                  placeholder="Contoh: Halo Krakit, saya ingin membuat sistem manajemen perpustakaan pakai Laravel & MySQL dengan deadline 2 minggu..."
                />
                <p className="label text-xs text-base-content/60">
                  Pesan akan otomatis terbuka di WhatsApp tanpa perlu menyimpan
                  nomor.
                </p>
              </fieldset>

              <div className="flex justify-end">
                <button type="submit" className="btn btn-primary gap-2">
                  <Send className="size-4" />
                  Kirim via WhatsApp
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </section>
  );
}
