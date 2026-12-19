"use client";

import { BookOpen, Pencil, Plus, Search, Trash2 } from "lucide-react";
import Link from "next/link";
import { useEffect, useMemo, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { tutorialReducer } from "@/hooks/reducers/tutorialReducer";
import { adminApi, getErrorMessage } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import {
  errorToast,
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { defaultTutorial } from "@/types/tutorial";

export default function TutorialInfoPage() {
  const [tutorials, dispatch] = useReducer(tutorialReducer, []);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState("");
  const [selectedId, setSelectedId] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getTutorials(controller.signal)
      .then((data) => dispatch({ type: "isi", payload: data }))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data tutorial"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return tutorials;
    return tutorials.filter(
      (t) =>
        t.name.toLowerCase().includes(q) ||
        (t.step?.name || "").toLowerCase().includes(q)
    );
  }, [tutorials, query]);

  const handleDelete = async () => {
    if (!selectedId) return;
    const idToast = loadingToast("Menghapus video tutorial...");
    try {
      const msg = await adminApi.deleteTutorial(selectedId);
      dispatch({
        type: "hapus",
        payload: [{ ...defaultTutorial, id: selectedId }],
      });
      loadingSuccessToast(idToast, msg || "Tutorial berhasil dihapus");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menghapus tutorial")
      );
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            Video Tutorial
          </h1>
          <p className="text-sm text-base-content/70">
            Kelola video pembelajaran khusus yang terhubung ke tiap milestone.
          </p>
        </div>
        <Link
          href="/admin/tutorial/tambah"
          className="btn btn-primary gap-1.5 w-fit"
        >
          <Plus className="size-4" />
          Upload Tutorial
        </Link>
      </div>

      <div className="card bg-base-200 border border-base-300">
        <div className="card-body p-4 sm:p-6 gap-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <label className="input input-sm bg-base-100 w-full sm:w-72">
              <Search className="size-4 text-base-content/50" />
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Cari judul tutorial atau step..."
              />
            </label>
            <span className="badge badge-ghost font-mono text-xs">
              {filtered.length} video
            </span>
          </div>

          {loading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="skeleton h-12 w-full rounded-lg" />
              ))}
            </div>
          ) : filtered.length === 0 ? (
            <div className="py-12 text-center space-y-2">
              <BookOpen className="size-9 text-base-content/30 mx-auto" />
              <p className="font-semibold">Belum ada video tutorial</p>
              <p className="text-xs text-base-content/60">
                Upload video tutorial pertama untuk mulai mengisi materi belajar.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="table">
                <thead>
                  <tr>
                    <th className="w-12">#</th>
                    <th>Milestone Step</th>
                    <th>Judul Tutorial</th>
                    <th>Dibuat Pada</th>
                    <th className="text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((t, i) => (
                    <tr key={t.id} className="hover:bg-base-300/40">
                      <th className="font-mono text-xs text-base-content/60">
                        {i + 1}
                      </th>
                      <td>
                        <span className="badge badge-primary badge-soft badge-sm">
                          {t.step?.name || "-"}
                        </span>
                      </td>
                      <td className="font-semibold capitalize">{t.name}</td>
                      <td className="text-xs text-base-content/70">
                        {formatDateTime(t.created_at)}
                      </td>
                      <td>
                        <div className="flex items-center justify-end gap-1.5">
                          <Link
                            href={`/admin/tutorial/update/${t.id}`}
                            className="btn btn-ghost btn-xs gap-1"
                          >
                            <Pencil className="size-3.5" />
                            Edit
                          </Link>
                          <button
                            type="button"
                            onClick={() => {
                              setSelectedId(t.id);
                              openModal("delete-tutorial-modal");
                            }}
                            className="btn btn-ghost btn-xs text-error gap-1"
                          >
                            <Trash2 className="size-3.5" />
                            Hapus
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      <ModalConfirmation
        id="delete-tutorial-modal"
        title="Hapus Video Tutorial?"
        message="File thumbnail dan video dari storage juga akan dihapus secara permanen."
        confirmLabel="Ya, Hapus"
        clickAction={handleDelete}
      />
    </div>
  );
}
