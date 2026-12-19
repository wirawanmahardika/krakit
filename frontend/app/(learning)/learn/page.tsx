"use client";

import {
  BookOpen,
  CheckCircle2,
  Clock,
  PlayCircle,
  Search,
  X,
} from "lucide-react";
import { useDeferredValue, useEffect, useMemo, useState } from "react";
import TutorialCard from "@/components/learning/TutorialCard";
import { getErrorMessage, learningApi } from "@/lib/api";
import { errorToast } from "@/lib/toast";
import type { LearningStepItem } from "@/types/overview";

type StatusFilter = "all" | "done" | "pending";

export default function LearnPage() {
  const [steps, setSteps] = useState<LearningStepItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState("");
  const deferredQuery = useDeferredValue(query);
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("all");

  useEffect(() => {
    const controller = new AbortController();
    learningApi
      .getOverview(controller.signal)
      .then((data) => {
        setSteps(data.steps || []);
      })
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat katalog materi"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const filteredSteps = useMemo(() => {
    const q = deferredQuery.trim().toLowerCase();
    return steps
      .filter((step) => {
        if (statusFilter === "done") return step.status;
        if (statusFilter === "pending") return !step.status;
        return true;
      })
      .map((step) => {
        if (!q) return step;
        const stepMatches = step.name.toLowerCase().includes(q);
        const matchingTutorials = step.tutorials.filter(
          (t) =>
            t.name.toLowerCase().includes(q) ||
            t.description.toLowerCase().includes(q)
        );
        if (stepMatches) return step;
        if (matchingTutorials.length > 0) {
          return { ...step, tutorials: matchingTutorials };
        }
        return null;
      })
      .filter((item): item is LearningStepItem => item !== null);
  }, [steps, deferredQuery, statusFilter]);

  const totalMatchingVideos = filteredSteps.reduce(
    (acc, step) => acc + step.tutorials.length,
    0
  );

  return (
    <div className="container mx-auto px-4 lg:px-8 py-6 lg:py-10 space-y-6">
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4">
        <div className="space-y-1">
          <span className="badge badge-accent badge-soft font-mono text-xs">
            KATALOG MATERI
          </span>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            Belajar Materi Terkait Project
          </h1>
          <p className="text-sm text-base-content/70">
            Semua video tutorial project-mu dikelompokkan berdasarkan milestone
            pengerjaan.
          </p>
        </div>

        <div className="text-xs font-mono text-base-content/60">
          {filteredSteps.length} milestone • {totalMatchingVideos} video
        </div>
      </div>

      {/* Search & Filter Toolbar */}
      <div className="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center justify-between bg-base-200 p-3 rounded-box border border-base-300">
        <label className="input input-sm bg-base-100 flex-1 max-w-md">
          <Search className="size-4 text-base-content/50" />
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Cari judul tutorial, topik, atau milestone..."
          />
          {query && (
            <button
              type="button"
              onClick={() => setQuery("")}
              className="btn btn-ghost btn-xs btn-circle"
              aria-label="Hapus pencarian"
            >
              <X className="size-3.5" />
            </button>
          )}
        </label>

        <div role="tablist" className="tabs tabs-box bg-base-100 p-1 w-fit">
          {(
            [
              { value: "all", label: "Semua" },
              { value: "done", label: "Selesai" },
              { value: "pending", label: "Proses" },
            ] as const
          ).map((tab) => (
            <button
              key={tab.value}
              type="button"
              role="tab"
              onClick={() => setStatusFilter(tab.value)}
              className={`tab tab-sm font-medium ${
                statusFilter === tab.value ? "tab-active" : ""
              }`}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {loading ? (
        <div className="space-y-4">
          {Array.from({ length: 3 }).map((_, idx) => (
            <div key={idx} className="skeleton h-20 w-full rounded-box" />
          ))}
        </div>
      ) : filteredSteps.length === 0 ? (
        <div className="card bg-base-200 border border-base-300">
          <div className="card-body items-center text-center py-14 gap-2">
            <BookOpen className="size-10 text-base-content/30" />
            <h2 className="font-semibold text-lg">Materi tidak ditemukan</h2>
            <p className="text-sm text-base-content/65">
              Coba ubah kata kunci pencarian atau pilih filter status lainnya.
            </p>
          </div>
        </div>
      ) : (
        <div className="space-y-4">
          {filteredSteps.map((step, index) => (
            <div
              key={step.id}
              className="collapse collapse-arrow bg-base-200 border border-base-300"
            >
              <input
                type="checkbox"
                defaultChecked={index === 0 || query.trim().length > 0}
              />
              <div className="collapse-title flex flex-wrap items-center justify-between gap-3 pr-12">
                <div className="flex items-center gap-3 min-w-0">
                  <span className="font-mono text-xs px-2 py-1 rounded-md bg-base-300 text-base-content/75">
                    #{index + 1}
                  </span>
                  <span className="font-bold text-base sm:text-lg truncate">
                    {step.name}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="badge badge-ghost badge-sm gap-1">
                    <PlayCircle className="size-3.5" />
                    {step.tutorials.length} video
                  </span>
                  <span
                    className={`badge badge-sm gap-1 ${
                      step.status
                        ? "badge-success badge-soft"
                        : "badge-warning badge-soft"
                    }`}
                  >
                    {step.status ? (
                      <>
                        <CheckCircle2 className="size-3" />
                        Selesai
                      </>
                    ) : (
                      <>
                        <Clock className="size-3" />
                        Proses
                      </>
                    )}
                  </span>
                </div>
              </div>

              <div className="collapse-content pt-2">
                {step.tutorials.length > 0 ? (
                  <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5 pt-2">
                    {step.tutorials.map((t) => (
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
                  <p className="text-sm text-base-content/60 italic py-4">
                    Belum ada video tutorial pada milestone ini.
                  </p>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
