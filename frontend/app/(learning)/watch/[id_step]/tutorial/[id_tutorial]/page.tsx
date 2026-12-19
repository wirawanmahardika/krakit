"use client";

import {
  ArrowLeft,
  ArrowRight,
  BookMarked,
  Calendar,
  ExternalLink,
  Play,
  Video,
} from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { getErrorMessage, learningApi } from "@/lib/api";
import { formatDate, formatHostname, toSafeExternalUrl } from "@/lib/format";
import { errorToast } from "@/lib/toast";
import type { StepType } from "@/types/step";
import type { TutorialType } from "@/types/tutorial";
import type { TutorialTambahanType } from "@/types/tutorialTambahan";

export default function WatchPage() {
  const params = useParams<{ id_step: string; id_tutorial: string }>();
  const idStep = params.id_step;
  const idTutorial = params.id_tutorial;

  const [step, setStep] = useState<StepType | null>(null);
  const [tutorial, setTutorial] = useState<TutorialType | null>(null);
  const [playlist, setPlaylist] = useState<TutorialType[]>([]);
  const [resources, setResources] = useState<TutorialTambahanType[]>([]);
  const [loadedKey, setLoadedKey] = useState<string>("");

  const currentKey = `${idStep}:${idTutorial}`;
  const loading = loadedKey !== currentKey;

  useEffect(() => {
    if (!idStep || !idTutorial) return;
    const controller = new AbortController();

    Promise.all([
      learningApi.getTutorial(idTutorial, controller.signal),
      learningApi.getTutorialsByStep(idStep, controller.signal),
      learningApi.getTutorialResources(idTutorial, controller.signal),
      learningApi.getStep(idStep, controller.signal).catch(() => null),
    ])
      .then(([currentTutorial, stepTutorials, tutorialResources, stepData]) => {
        setTutorial(currentTutorial);
        setPlaylist(stepTutorials);
        setResources(tutorialResources);
        setStep(stepData);
      })
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat video tutorial"));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoadedKey(currentKey);
        }
      });

    return () => controller.abort();
  }, [idStep, idTutorial, currentKey]);

  const { prevTutorial, nextTutorial } = useMemo(() => {
    const currentId = Number(idTutorial);
    const idx = playlist.findIndex((t) => t.id === currentId);
    if (idx === -1) return { prevTutorial: null, nextTutorial: null };
    return {
      prevTutorial: idx > 0 ? playlist[idx - 1] : null,
      nextTutorial: idx < playlist.length - 1 ? playlist[idx + 1] : null,
    };
  }, [playlist, idTutorial]);

  return (
    <div className="container mx-auto px-4 lg:px-8 py-6 space-y-6">
      {/* Breadcrumbs */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="breadcrumbs text-xs sm:text-sm">
          <ul>
            <li>
              <Link href="/home">Progress</Link>
            </li>
            <li>
              <Link href="/learn">{step?.name || `Milestone #${idStep}`}</Link>
            </li>
            <li className="text-primary font-medium truncate max-w-xs">
              {tutorial?.name || "Memuat..."}
            </li>
          </ul>
        </div>
        <Link href="/learn" className="btn btn-ghost btn-xs sm:btn-sm gap-1.5">
          <ArrowLeft className="size-3.5" />
          Semua Materi
        </Link>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        {/* Main Theater Column */}
        <div className="lg:col-span-8 space-y-6">
          <div className="rounded-box overflow-hidden bg-black border border-base-300 shadow-2xl aspect-video">
            {loading ? (
              <div className="skeleton w-full h-full rounded-none" />
            ) : tutorial?.video ? (
              <video
                key={tutorial.video}
                className="w-full h-full object-contain"
                controls
                poster={tutorial.thumbnail || undefined}
                preload="metadata"
              >
                <source src={tutorial.video} type="video/mp4" />
              </video>
            ) : (
              <div className="w-full h-full flex flex-col items-center justify-center text-base-content/50 gap-2">
                <Video className="size-10" />
                <p className="text-sm">Video tidak tersedia</p>
              </div>
            )}
          </div>

          {/* Tutorial Metadata & Prev/Next Controls */}
          <div className="card bg-base-200 border border-base-300">
            <div className="card-body p-5 sm:p-6 gap-4">
              {loading ? (
                <div className="space-y-3">
                  <div className="skeleton h-7 w-2/3" />
                  <div className="skeleton h-4 w-full" />
                  <div className="skeleton h-4 w-5/6" />
                </div>
              ) : (
                <>
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="space-y-1.5">
                      <div className="flex flex-wrap items-center gap-2">
                        {step && (
                          <span className="badge badge-primary badge-soft badge-sm">
                            {step.name}
                          </span>
                        )}
                        {tutorial?.created_at && (
                          <span className="inline-flex items-center gap-1 text-xs text-base-content/60">
                            <Calendar className="size-3.5" />
                            {formatDate(tutorial.created_at)}
                          </span>
                        )}
                      </div>
                      <h1 className="text-xl sm:text-2xl font-bold capitalize">
                        {tutorial?.name}
                      </h1>
                    </div>

                    <div className="join">
                      {prevTutorial ? (
                        <Link
                          href={`/watch/${prevTutorial.id_step}/tutorial/${prevTutorial.id}`}
                          className="btn btn-sm btn-outline join-item gap-1"
                        >
                          <ArrowLeft className="size-3.5" />
                          Sebelumnya
                        </Link>
                      ) : (
                        <button
                          type="button"
                          disabled
                          className="btn btn-sm btn-outline join-item gap-1"
                        >
                          <ArrowLeft className="size-3.5" />
                          Sebelumnya
                        </button>
                      )}
                      {nextTutorial ? (
                        <Link
                          href={`/watch/${nextTutorial.id_step}/tutorial/${nextTutorial.id}`}
                          className="btn btn-sm btn-primary join-item gap-1"
                        >
                          Selanjutnya
                          <ArrowRight className="size-3.5" />
                        </Link>
                      ) : (
                        <button
                          type="button"
                          disabled
                          className="btn btn-sm btn-outline join-item gap-1"
                        >
                          Selanjutnya
                          <ArrowRight className="size-3.5" />
                        </button>
                      )}
                    </div>
                  </div>

                  <p className="text-sm sm:text-base text-base-content/80 leading-relaxed whitespace-pre-line">
                    {tutorial?.description}
                  </p>
                </>
              )}
            </div>
          </div>

          {/* Curated Additional Resources */}
          <div className="card bg-base-200 border border-base-300">
            <div className="card-body p-5 sm:p-6 gap-4">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <BookMarked className="size-5 text-accent" />
                  <h2 className="font-bold text-lg">Sumber Belajar Tambahan</h2>
                </div>
                <span className="badge badge-ghost badge-sm font-mono">
                  {resources.length} tautan
                </span>
              </div>

              {loading ? (
                <div className="space-y-2">
                  <div className="skeleton h-14 w-full rounded-box" />
                  <div className="skeleton h-14 w-full rounded-box" />
                </div>
              ) : resources.length > 0 ? (
                <div className="grid sm:grid-cols-2 gap-3">
                  {resources.map((res) => {
                    const safeHref = toSafeExternalUrl(res.link);
                    if (!safeHref) return null;
                    return (
                      <a
                        key={res.id}
                        href={safeHref}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="flex items-center justify-between gap-3 p-3.5 rounded-xl bg-base-100 border border-base-300 hover:border-accent transition-colors group"
                      >
                        <div className="min-w-0">
                          <p className="font-semibold text-sm truncate group-hover:text-accent transition-colors">
                            {res.name}
                          </p>
                          <p className="text-xs text-base-content/60 font-mono truncate">
                            {formatHostname(safeHref)}
                          </p>
                        </div>
                        <ExternalLink className="size-4 text-base-content/50 group-hover:text-accent shrink-0" />
                      </a>
                    );
                  })}
                </div>
              ) : (
                <div className="p-6 rounded-xl bg-base-100/70 border border-dashed border-base-300 text-center text-sm text-base-content/60">
                  Belum ada referensi tambahan untuk video ini.
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Playlist Sidebar */}
        <aside className="lg:col-span-4 lg:sticky lg:top-24">
          <div className="card bg-base-200 border border-base-300">
            <div className="card-body p-4 sm:p-5 gap-3">
              <div className="flex items-center justify-between pb-2 border-b border-base-300">
                <h2 className="font-bold text-base">Daftar Materi Step Ini</h2>
                <span className="badge badge-primary badge-soft badge-sm font-mono">
                  {playlist.length} video
                </span>
              </div>

              {loading ? (
                <div className="space-y-2.5">
                  {Array.from({ length: 3 }).map((_, i) => (
                    <div key={i} className="skeleton h-16 w-full rounded-xl" />
                  ))}
                </div>
              ) : playlist.length === 0 ? (
                <p className="text-sm text-base-content/60 py-6 text-center">
                  Tidak ada daftar materi lain di step ini.
                </p>
              ) : (
                <ul className="space-y-2 max-h-[65vh] overflow-y-auto pr-1">
                  {playlist.map((item, idx) => {
                    const isCurrent = item.id === Number(idTutorial);
                    return (
                      <li key={item.id}>
                        <Link
                          href={`/watch/${item.id_step}/tutorial/${item.id}`}
                          className={`flex items-center gap-3 p-2.5 rounded-xl border transition-colors ${
                            isCurrent
                              ? "bg-primary/15 border-primary"
                              : "bg-base-100 border-base-300/70 hover:border-base-content/25"
                          }`}
                        >
                          <div className="relative w-24 aspect-video rounded-lg overflow-hidden bg-base-300 shrink-0">
                            {item.thumbnail && (
                              <img
                                src={item.thumbnail}
                                alt={item.name}
                                loading="lazy"
                                decoding="async"
                                className="w-full h-full object-cover"
                              />
                            )}
                            {isCurrent && (
                              <div className="absolute inset-0 bg-primary/50 flex items-center justify-center">
                                <Play className="size-4 text-primary-content fill-current" />
                              </div>
                            )}
                          </div>
                          <div className="min-w-0 flex-1">
                            <span className="text-[11px] font-mono text-base-content/55 block">
                              {isCurrent
                                ? "SEDANG DIPUTAR"
                                : `MATERI #${idx + 1}`}
                            </span>
                            <p
                              className={`text-sm font-semibold line-clamp-2 capitalize ${
                                isCurrent ? "text-primary" : ""
                              }`}
                            >
                              {item.name}
                            </p>
                          </div>
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              )}
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}
