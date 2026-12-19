"use client";

import {
  BookOpen,
  CheckCircle2,
  Clock,
  Footprints,
  LibraryBig,
  Plus,
  Users,
} from "lucide-react";
import Link from "next/link";
import { type CSSProperties, useEffect, useState } from "react";
import { adminApi, getErrorMessage } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { errorToast } from "@/lib/toast";
import type { AdminDashboard } from "@/types/overview";

export default function AdminDashboardPage() {
  const [dashboard, setDashboard] = useState<AdminDashboard | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getDashboard(controller.signal)
      .then((data) => setDashboard(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat ringkasan dashboard"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const stats = dashboard?.stats;

  return (
    <div className="space-y-8">
      {/* Header + Quick Actions */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <span className="badge badge-primary badge-soft font-mono text-xs mb-1">
            ADMIN COMMAND CENTER
          </span>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            Dashboard Overview
          </h1>
          <p className="text-sm text-base-content/70">
            Pantau progress seluruh mahasiswa, milestone aktif, dan distribusi
            materi belajar.
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          <Link href="/admin/user/tambah" className="btn btn-primary btn-sm gap-1.5">
            <Plus className="size-4" />
            Mahasiswa
          </Link>
          <Link href="/admin/step/tambah" className="btn btn-outline btn-sm gap-1.5">
            <Plus className="size-4" />
            Step
          </Link>
          <Link href="/admin/tutorial/tambah" className="btn btn-outline btn-sm gap-1.5">
            <Plus className="size-4" />
            Tutorial
          </Link>
        </div>
      </div>

      {/* KPI Cards */}
      <section className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        <div className="stats bg-base-200 border border-base-300 shadow-xs">
          <div className="stat">
            <div className="stat-figure text-primary">
              <Users className="size-7" />
            </div>
            <div className="stat-title">Total Mahasiswa</div>
            <div className="stat-value text-3xl">
              {loading ? (
                <span className="skeleton inline-block h-8 w-14" />
              ) : (
                stats?.total_users ?? 0
              )}
            </div>
            <div className="stat-desc">
              <Link href="/admin/user" className="link link-hover">
                Kelola akun mahasiswa →
              </Link>
            </div>
          </div>
        </div>

        <div className="stats bg-base-200 border border-base-300 shadow-xs">
          <div className="stat">
            <div className="stat-figure">
              <div
                className="radial-progress text-success text-xs font-bold"
                style={
                  {
                    "--value": stats?.completion_rate ?? 0,
                    "--size": "3.25rem",
                    "--thickness": "4px",
                  } as CSSProperties
                }
                aria-valuenow={stats?.completion_rate ?? 0}
                role="progressbar"
              >
                {stats?.completion_rate ?? 0}%
              </div>
            </div>
            <div className="stat-title">Milestone Selesai</div>
            <div className="stat-value text-3xl text-success">
              {loading ? (
                <span className="skeleton inline-block h-8 w-14" />
              ) : (
                `${stats?.completed_steps ?? 0}/${stats?.total_steps ?? 0}`
              )}
            </div>
            <div className="stat-desc">
              {stats?.pending_steps ?? 0} step masih berjalan
            </div>
          </div>
        </div>

        <div className="stats bg-base-200 border border-base-300 shadow-xs">
          <div className="stat">
            <div className="stat-figure text-accent">
              <BookOpen className="size-7" />
            </div>
            <div className="stat-title">Video Tutorial</div>
            <div className="stat-value text-3xl text-accent">
              {loading ? (
                <span className="skeleton inline-block h-8 w-14" />
              ) : (
                stats?.total_tutorials ?? 0
              )}
            </div>
            <div className="stat-desc">
              <Link href="/admin/tutorial" className="link link-hover">
                Kelola video materi →
              </Link>
            </div>
          </div>
        </div>

        <div className="stats bg-base-200 border border-base-300 shadow-xs">
          <div className="stat">
            <div className="stat-figure text-secondary">
              <LibraryBig className="size-7" />
            </div>
            <div className="stat-title">Referensi Belajar</div>
            <div className="stat-value text-3xl">
              {loading ? (
                <span className="skeleton inline-block h-8 w-14" />
              ) : (
                stats?.total_resources ?? 0
              )}
            </div>
            <div className="stat-desc">
              <Link href="/admin/tutorial-tambahan" className="link link-hover">
                Kelola sumber belajar →
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Main Analytics Grid */}
      <section className="grid grid-cols-1 xl:grid-cols-12 gap-6">
        {/* Student Progress Table */}
        <div className="xl:col-span-7 card bg-base-200 border border-base-300">
          <div className="card-body p-5 sm:p-6 gap-4">
            <div className="flex items-center justify-between">
              <h2 className="card-title text-lg">Progress Project Mahasiswa</h2>
              <Link href="/admin/user" className="btn btn-ghost btn-xs">
                Lihat Semua
              </Link>
            </div>

            {loading ? (
              <div className="space-y-3">
                {Array.from({ length: 4 }).map((_, i) => (
                  <div key={i} className="skeleton h-12 w-full rounded-lg" />
                ))}
              </div>
            ) : !dashboard?.user_progress.length ? (
              <p className="text-sm text-base-content/60 py-8 text-center">
                Belum ada data mahasiswa.
              </p>
            ) : (
              <div className="overflow-x-auto">
                <table className="table table-sm">
                  <thead>
                    <tr>
                      <th>Mahasiswa</th>
                      <th>Milestone</th>
                      <th>Progress</th>
                      <th className="text-right">Bergabung</th>
                    </tr>
                  </thead>
                  <tbody>
                    {dashboard.user_progress.map((u) => (
                      <tr key={u.id} className="hover:bg-base-300/40">
                        <td className="font-semibold">{u.username}</td>
                        <td className="font-mono text-xs">
                          {u.completed_steps}/{u.total_steps} step
                        </td>
                        <td className="w-44">
                          <div className="flex items-center gap-2">
                            <progress
                              className="progress progress-primary w-24"
                              value={u.completion_rate}
                              max={100}
                            />
                            <span className="text-xs font-mono">
                              {u.completion_rate}%
                            </span>
                          </div>
                        </td>
                        <td className="text-right text-xs text-base-content/65">
                          {formatDate(u.created_at)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>

        {/* Recent Activity Column */}
        <div className="xl:col-span-5 space-y-6">
          <div className="card bg-base-200 border border-base-300">
            <div className="card-body p-5 gap-3">
              <div className="flex items-center justify-between">
                <h2 className="font-bold text-base flex items-center gap-2">
                  <Footprints className="size-4 text-primary" />
                  Milestone Terbaru
                </h2>
                <Link href="/admin/step" className="btn btn-ghost btn-xs">
                  Semua
                </Link>
              </div>
              {loading ? (
                <div className="space-y-2">
                  <div className="skeleton h-11 w-full rounded-lg" />
                  <div className="skeleton h-11 w-full rounded-lg" />
                </div>
              ) : !dashboard?.recent_steps.length ? (
                <p className="text-xs text-base-content/60 py-4 text-center">
                  Belum ada milestone.
                </p>
              ) : (
                <ul className="space-y-2">
                  {dashboard.recent_steps.map((st) => (
                    <li
                      key={st.id}
                      className="flex items-center justify-between gap-2 p-2.5 rounded-xl bg-base-100 border border-base-300/70"
                    >
                      <div className="min-w-0">
                        <p className="text-sm font-medium truncate">{st.name}</p>
                        <p className="text-xs text-base-content/60">
                          @{st.username} • {formatDate(st.created_at)}
                        </p>
                      </div>
                      <span
                        className={`badge badge-xs shrink-0 gap-1 ${
                          st.status
                            ? "badge-success badge-soft"
                            : "badge-warning badge-soft"
                        }`}
                      >
                        {st.status ? (
                          <CheckCircle2 className="size-3" />
                        ) : (
                          <Clock className="size-3" />
                        )}
                        {st.status ? "Selesai" : "Proses"}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>

          <div className="card bg-base-200 border border-base-300">
            <div className="card-body p-5 gap-3">
              <div className="flex items-center justify-between">
                <h2 className="font-bold text-base flex items-center gap-2">
                  <BookOpen className="size-4 text-accent" />
                  Video Tutorial Terbaru
                </h2>
                <Link href="/admin/tutorial" className="btn btn-ghost btn-xs">
                  Semua
                </Link>
              </div>
              {loading ? (
                <div className="space-y-2">
                  <div className="skeleton h-11 w-full rounded-lg" />
                  <div className="skeleton h-11 w-full rounded-lg" />
                </div>
              ) : !dashboard?.recent_tutorials.length ? (
                <p className="text-xs text-base-content/60 py-4 text-center">
                  Belum ada tutorial.
                </p>
              ) : (
                <ul className="space-y-2">
                  {dashboard.recent_tutorials.map((tut) => (
                    <li
                      key={tut.id}
                      className="flex items-center justify-between gap-2 p-2.5 rounded-xl bg-base-100 border border-base-300/70"
                    >
                      <div className="min-w-0">
                        <p className="text-sm font-medium truncate capitalize">
                          {tut.name}
                        </p>
                        <p className="text-xs text-base-content/60 truncate">
                          Step: {tut.step_name}
                        </p>
                      </div>
                      <Link
                        href={`/admin/tutorial/update/${tut.id}`}
                        className="btn btn-ghost btn-xs shrink-0"
                      >
                        Edit
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
