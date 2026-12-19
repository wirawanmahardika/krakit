"use client";

import {
  BookOpen,
  CheckCircle2,
  Clock,
  FolderKanban,
  Library,
  PlayCircle,
  Sparkles,
} from "lucide-react";
import Link from "next/link";
import { type CSSProperties, useEffect, useState } from "react";
import TutorialCard from "@/components/learning/TutorialCard";
import { useUserAuth } from "@/hooks/useAuth";
import { getErrorMessage, learningApi } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { errorToast } from "@/lib/toast";
import type { LearningOverview, LearningStepItem } from "@/types/overview";

export default function HomePage() {
  useUserAuth();

  const [overview, setOverview] = useState<LearningOverview | null>(null);
  const [selectedStepId, setSelectedStepId] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const controller = new AbortController();
    learningApi
      .getOverview(controller.signal)
      .then((data) => {
        setOverview(data);
        if (data.steps.length > 0) {
          const firstIncomplete = data.steps.find((s) => !s.status);
          setSelectedStepId(firstIncomplete?.id ?? data.steps[0].id);
        }
      })
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat progress project"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const steps = overview?.steps ?? [];
  const activeStep: LearningStepItem | undefined =
    steps.find((s) => s.id === selectedStepId) ?? steps[0];
  const stats = overview?.stats;

  return (
    <div className="container mx-auto px-4 lg:px-8 py-6 lg:py-10 space-y-8">
      {/* Hero Summary Banner */}
      <section className="card bg-base-200 border border-base-300 bg-hero-glow overflow-hidden">
        <div className="card-body p-6 lg:p-8">
          {loading ? (
            <div className="flex flex-col md:flex-row items-center justify-between gap-6">
              <div className="space-y-3 w-full max-w-md">
                <div className="skeleton h-5 w-36" />
                <div className="skeleton h-9 w-64" />
                <div className="skeleton h-4 w-full" />
              </div>
              <div className="skeleton size-24 rounded-full shrink-0" />
            </div>
          ) : (
            <div className="flex flex-col md:flex-row md:items-center justify-between gap-6">
              <div className="space-y-2">
                <span className="badge badge-primary badge-soft gap-1.5 font-mono text-xs">
                  <Sparkles className="size-3" />
                  STUDENT WORKSPACE
                </span>
                <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
                  Halo,{" "}
                  <span className="text-primary">
                    {overview?.user.username || "Mahasiswa"}
                  </span>
                </h1>
                <p className="text-sm sm:text-base text-base-content/75 max-w-xl">
                  Pantau setiap tahapan pengerjaan project-mu dan pelajari video
                  tutorial yang disiapkan khusus untuk setiap milestone.
                </p>
              </div>

              <div className="flex items-center gap-5 bg-base-100/80 backdrop-blur-xs border border-base-300 rounded-box px-5 py-4 shrink-0">
                <div
                  className="radial-progress text-primary font-bold text-base"
                  style={
                    {
                      "--value": stats?.completion_rate ?? 0,
                      "--size": "4.5rem",
                      "--thickness": "6px",
                    } as CSSProperties
                  }
                  aria-valuenow={stats?.completion_rate ?? 0}
                  role="progressbar"
                >
                  {stats?.completion_rate ?? 0}%
                </div>
                <div>
                  <p className="text-xs text-base-content/60 font-medium">
                    Progress Project
                  </p>
                  <p className="text-lg font-bold">
                    {stats?.completed_steps ?? 0} / {stats?.total_steps ?? 0}{" "}
                    Step
                  </p>
                  <Link
                    href="/learn"
                    className="link link-accent text-xs font-medium inline-flex items-center gap-1 mt-0.5"
                  >
                    Buka semua materi →
                  </Link>
                </div>
              </div>
            </div>
          )}
        </div>
      </section>

      {/* KPI Stats */}
      <section className="stats stats-vertical sm:stats-horizontal w-full bg-base-200 border border-base-300 shadow-xs">
        <div className="stat">
          <div className="stat-figure text-primary">
            <FolderKanban className="size-6" />
          </div>
          <div className="stat-title">Total Milestone</div>
          <div className="stat-value text-2xl">
            {loading ? (
              <span className="skeleton inline-block h-7 w-12" />
            ) : (
              stats?.total_steps ?? 0
            )}
          </div>
          <div className="stat-desc">Tahapan pengerjaan project</div>
        </div>

        <div className="stat">
          <div className="stat-figure text-success">
            <CheckCircle2 className="size-6" />
          </div>
          <div className="stat-title">Selesai</div>
          <div className="stat-value text-2xl text-success">
            {loading ? (
              <span className="skeleton inline-block h-7 w-12" />
            ) : (
              stats?.completed_steps ?? 0
            )}
          </div>
          <div className="stat-desc">
            {stats?.pending_steps ?? 0} milestone dalam proses
          </div>
        </div>

        <div className="stat">
          <div className="stat-figure text-accent">
            <PlayCircle className="size-6" />
          </div>
          <div className="stat-title">Video Tutorial</div>
          <div className="stat-value text-2xl text-accent">
            {loading ? (
              <span className="skeleton inline-block h-7 w-12" />
            ) : (
              stats?.total_tutorials ?? 0
            )}
          </div>
          <div className="stat-desc">Penjelasan khusus project-mu</div>
        </div>

        <div className="stat">
          <div className="stat-figure text-secondary">
            <Library className="size-6" />
          </div>
          <div className="stat-title">Referensi Belajar</div>
          <div className="stat-value text-2xl">
            {loading ? (
              <span className="skeleton inline-block h-7 w-12" />
            ) : (
              stats?.total_resources ?? 0
            )}
          </div>
          <div className="stat-desc">Dokumentasi & bacaan pilihan</div>
        </div>
      </section>

      {/* Interactive Roadmap + Video Workspace */}
      <section className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <div className="lg:col-span-5 xl:col-span-4 space-y-3 lg:sticky lg:top-24">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-bold">Roadmap Pengerjaan</h2>
            <span className="text-xs text-base-content/60 font-mono">
              Klik step untuk lihat video
            </span>
          </div>

          {loading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="skeleton h-16 w-full rounded-box" />
              ))}
            </div>
          ) : steps.length === 0 ? (
            <div className="card bg-base-200 border border-base-300">
              <div className="card-body items-center text-center py-10 gap-2">
                <FolderKanban className="size-8 text-base-content/30" />
                <p className="font-semibold">Belum ada milestone</p>
                <p className="text-xs text-base-content/65">
                  Tim Krakit akan segera menambahkan tahapan pengerjaan
                  project-mu di sini.
                </p>
              </div>
            </div>
          ) : (
            <div className="space-y-2.5">
              {steps.map((step, index) => {
                const isSelected = activeStep?.id === step.id;
                return (
                  <button
                    key={step.id}
                    type="button"
                    onClick={() => setSelectedStepId(step.id)}
                    className={`w-full text-left p-4 rounded-box border transition-all cursor-pointer flex items-start gap-3.5 ${
                      isSelected
                        ? "bg-primary/12 border-primary shadow-sm"
                        : "bg-base-200 border-base-300 hover:border-base-content/25"
                    }`}
                  >
                    <div
                      className={`size-8 rounded-full flex items-center justify-center shrink-0 text-xs font-bold font-mono mt-0.5 ${
                        step.status
                          ? "bg-success text-success-content"
                          : isSelected
                            ? "bg-primary text-primary-content"
                            : "bg-base-300 text-base-content/75"
                      }`}
                    >
                      {step.status ? (
                        <CheckCircle2 className="size-4" />
                      ) : (
                        index + 1
                      )}
                    </div>

                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex items-center justify-between gap-2">
                        <p className="font-semibold text-sm truncate">
                          {step.name}
                        </p>
                        <span
                          className={`badge badge-xs shrink-0 ${
                            step.status
                              ? "badge-success badge-soft"
                              : "badge-warning badge-soft"
                          }`}
                        >
                          {step.status ? "Selesai" : "Proses"}
                        </span>
                      </div>
                      <div className="flex items-center gap-3 text-xs text-base-content/60">
                        <span className="inline-flex items-center gap-1">
                          <PlayCircle className="size-3.5" />
                          {step.tutorials.length} video
                        </span>
                        <span className="inline-flex items-center gap-1">
                          <Clock className="size-3.5" />
                          {formatDate(step.created_at)}
                        </span>
                      </div>
                    </div>
                  </button>
                );
              })}
            </div>
          )}
        </div>

        <div className="lg:col-span-7 xl:col-span-8 space-y-4">
          {activeStep ? (
            <>
              <div className="flex flex-wrap items-center justify-between gap-3 pb-2 border-b border-base-300">
                <div>
                  <span className="text-xs font-mono text-base-content/60">
                    MATERI PADA MILESTONE
                  </span>
                  <h2 className="text-xl font-bold">{activeStep.name}</h2>
                </div>
                <span
                  className={`badge gap-1.5 ${
                    activeStep.status
                      ? "badge-success badge-soft"
                      : "badge-warning badge-soft"
                  }`}
                >
                  {activeStep.status ? (
                    <>
                      <CheckCircle2 className="size-3.5" />
                      Milestone Selesai
                    </>
                  ) : (
                    <>
                      <Clock className="size-3.5" />
                      Sedang Dikerjakan
                    </>
                  )}
                </span>
              </div>

              {activeStep.tutorials.length > 0 ? (
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-5">
                  {activeStep.tutorials.map((t) => (
                    <TutorialCard
                      key={t.id}
                      id={t.id}
                      idStep={t.id_step}
                      name={t.name}
                      thumbnail={t.thumbnail}
                      description={t.description}
                      resourcesCount={t.resources_count}
                    />
                  ))}
                </div>
              ) : (
                <div className="card bg-base-200 border border-dashed border-base-300">
                  <div className="card-body items-center text-center py-14 gap-2">
                    <BookOpen className="size-9 text-base-content/30" />
                    <h3 className="font-semibold">
                      Belum ada video tutorial di milestone ini
                    </h3>
                    <p className="text-sm text-base-content/65 max-w-md">
                      Video penjelasan untuk tahapan ini sedang disiapkan atau
                      pilih milestone lainnya di sebelah kiri.
                    </p>
                  </div>
                </div>
              )}
            </>
          ) : (
            !loading && (
              <div className="card bg-base-200 border border-base-300">
                <div className="card-body items-center text-center py-16 gap-2">
                  <PlayCircle className="size-10 text-base-content/30" />
                  <p className="font-semibold">
                    Pilih milestone untuk melihat video tutorial
                  </p>
                </div>
              </div>
            )
          )}
        </div>
      </section>
    </div>
  );
}
