"use client";

import {
  ArrowLeft,
  ArrowRight,
  CheckCircle2,
  Eye,
  EyeOff,
  Lock,
  ShieldCheck,
  User,
} from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { type FormEvent, useEffect, useState } from "react";
import BrandLogo from "@/components/BrandLogo";
import ThemeToggle from "@/components/ThemeToggle";
import { authApi, getErrorMessage } from "@/lib/api";
import { errorToast, successToast } from "@/lib/toast";

type LoginFormProps = {
  mode: "user" | "admin";
};

const highlights = [
  "Pantau progress milestone project secara real-time",
  "Akses video tutorial eksklusif yang dibuat khusus untuk project-mu",
  "Jelajahi referensi belajar terkurasi di setiap materi",
];

export default function LoginForm({ mode }: LoginFormProps) {
  const router = useRouter();
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const isAdmin = mode === "admin";

  useEffect(() => {
    const token = localStorage.getItem("token");
    const role = localStorage.getItem("role");
    if (isAdmin) {
      if (token && role === "admin") {
        router.replace("/admin");
      }
    } else if (token) {
      router.replace("/home");
    }
  }, [isAdmin, router]);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting) return;

    const formData = new FormData(e.currentTarget);
    const username = String(formData.get("username") || "").trim();
    const password = String(formData.get("password") || "");

    setSubmitting(true);
    try {
      const res = await authApi.login(username, password);
      if (isAdmin && res.role !== "admin") {
        errorToast("Akun ini tidak memiliki akses admin");
        setSubmitting(false);
        return;
      }

      localStorage.setItem("token", res.token);
      if (res.role) {
        localStorage.setItem("role", res.role);
      }

      successToast(
        isAdmin ? "Selamat datang di Admin Console" : `Selamat datang, ${username}!`
      );
      router.push(isAdmin ? "/admin" : "/home");
    } catch (error) {
      errorToast(getErrorMessage(error, "Terjadi kesalahan saat login"));
      setSubmitting(false);
    }
  };

  return (
    <main className="min-h-screen grid lg:grid-cols-12 bg-base-100">
      <aside className="hidden lg:flex lg:col-span-5 flex-col justify-between p-10 bg-base-200 border-r border-base-300 bg-hero-glow relative overflow-hidden">
        <div className="absolute inset-0 bg-grid-pattern opacity-45 pointer-events-none" />
        <div className="relative z-10">
          <Link href="/">
            <BrandLogo size="lg" suffix={isAdmin ? "Admin" : undefined} />
          </Link>
        </div>

        <div className="relative z-10 space-y-6">
          <span className="badge badge-primary badge-soft font-mono">
            {isAdmin ? "OPERATIONAL CONSOLE" : "STUDENT WORKSPACE"}
          </span>
          <h2 className="text-3xl font-bold tracking-tight leading-tight">
            {isAdmin
              ? "Kelola Mahasiswa, Milestone, dan Video Tutorial dalam Satu Tempat."
              : "Rakit Project IT-mu Sambil Memahami Setiap Baris Kodenya."}
          </h2>
          <ul className="space-y-3">
            {highlights.map((item) => (
              <li
                key={item}
                className="flex items-start gap-2.5 text-sm text-base-content/80"
              >
                <CheckCircle2 className="size-4 text-accent shrink-0 mt-0.5" />
                <span>{item}</span>
              </li>
            ))}
          </ul>
        </div>

        <p className="relative z-10 text-xs text-base-content/55 font-mono">
          Krakit — Build. Track. Understand.
        </p>
      </aside>

      <section className="lg:col-span-7 flex flex-col justify-between p-6 sm:p-10">
        <div className="flex items-center justify-between">
          <Link href="/" className="btn btn-ghost btn-sm gap-1.5">
            <ArrowLeft className="size-4" />
            Beranda
          </Link>
          <ThemeToggle />
        </div>

        <div className="w-full max-w-md mx-auto my-auto py-8">
          <div className="lg:hidden mb-6 flex justify-center">
            <BrandLogo size="lg" suffix={isAdmin ? "Admin" : undefined} />
          </div>

          <div className="card bg-base-200 border border-base-300 shadow-xl">
            <div className="card-body p-6 sm:p-8 gap-6">
              <div className="space-y-1.5">
                <div className="flex items-center gap-2">
                  {isAdmin && (
                    <ShieldCheck className="size-5 text-primary shrink-0" />
                  )}
                  <h1 className="text-2xl font-bold tracking-tight">
                    {isAdmin ? "Masuk Admin Console" : "Masuk ke Akunmu"}
                  </h1>
                </div>
                <p className="text-sm text-base-content/70">
                  {isAdmin
                    ? "Gunakan kredensial administrator untuk mengelola platform."
                    : "Masukkan username dan password yang diberikan tim Krakit."}
                </p>
              </div>

              <form onSubmit={handleSubmit} className="space-y-4">
                <fieldset className="fieldset">
                  <legend className="fieldset-legend">Username</legend>
                  <label className="input w-full bg-base-100">
                    <User className="size-4 text-base-content/50" />
                    <input
                      type="text"
                      name="username"
                      id="username"
                      placeholder="Masukkan username"
                      autoComplete={isAdmin ? "off" : "username"}
                      required
                    />
                  </label>
                </fieldset>

                <fieldset className="fieldset">
                  <legend className="fieldset-legend">Password</legend>
                  <label className="input w-full bg-base-100">
                    <Lock className="size-4 text-base-content/50" />
                    <input
                      type={showPassword ? "text" : "password"}
                      name="password"
                      id="password"
                      placeholder="Masukkan password"
                      autoComplete={isAdmin ? "off" : "current-password"}
                      required
                    />
                    <button
                      type="button"
                      onClick={() => setShowPassword((prev) => !prev)}
                      className="btn btn-ghost btn-xs btn-circle"
                      aria-label={
                        showPassword
                          ? "Sembunyikan password"
                          : "Tampilkan password"
                      }
                    >
                      {showPassword ? (
                        <EyeOff className="size-4 text-base-content/60" />
                      ) : (
                        <Eye className="size-4 text-base-content/60" />
                      )}
                    </button>
                  </label>
                </fieldset>

                <button
                  type="submit"
                  disabled={submitting}
                  className="btn btn-primary btn-block gap-2 mt-2"
                >
                  {submitting ? (
                    <>
                      <span className="loading loading-spinner loading-sm" />
                      Memverifikasi...
                    </>
                  ) : (
                    <>
                      Masuk
                      <ArrowRight className="size-4" />
                    </>
                  )}
                </button>
              </form>
            </div>
          </div>
        </div>

        <p className="text-center text-xs text-base-content/55">
          {isAdmin
            ? "Area khusus pengelola Krakit."
            : "Belum punya akun? Hubungi Krakit melalui halaman utama untuk mulai project."}
        </p>
      </section>
    </main>
  );
}
