"use client";

import {
  ExternalLink,
  LibraryBig,
  Pencil,
  Plus,
  Search,
  Trash2,
} from "lucide-react";
import Link from "next/link";
import { useDeferredValue, useEffect, useMemo, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { adminApi, getErrorMessage } from "@/lib/api";
import { formatHostname, toSafeExternalUrl } from "@/lib/format";
import {
  errorToast,
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { listReducer } from "@/reducers/listReducer";
import type { TutorialTambahanType } from "@/types/tutorialTambahan";

export default function TutorialTambahanInfoPage() {
  const [resources, dispatch] = useReducer(
    listReducer<TutorialTambahanType>,
    []
  );
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState("");
  const deferredQuery = useDeferredValue(query);
  const [selectedId, setSelectedId] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getResources(controller.signal)
      .then((data) => dispatch({ type: "set", payload: data }))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat referensi belajar"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const filtered = useMemo(() => {
    const q = deferredQuery.trim().toLowerCase();
    if (!q) return resources;
    return resources.filter(
      (r) =>
        r.name.toLowerCase().includes(q) ||
        r.link.toLowerCase().includes(q) ||
        (r.tutorial?.name || "").toLowerCase().includes(q)
    );
  }, [resources, deferredQuery]);

  const handleDelete = async () => {
    if (!selectedId) return;
    const idToast = loadingToast("Menghapus referensi belajar...");
    try {
      const msg = await adminApi.deleteResource(selectedId);
      dispatch({ type: "remove", id: selectedId });
      loadingSuccessToast(idToast, msg || "Referensi berhasil dihapus");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menghapus referensi")
      );
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            Referensi Belajar
          </h1>
          <p className="text-sm text-base-content/70">
            Tautan dokumentasi resmi, artikel, dan sumber belajar tambahan per
            tutorial.
          </p>
        </div>
        <Link
          href="/admin/tutorial-tambahan/tambah"
          className="btn btn-primary gap-1.5 w-fit"
        >
          <Plus className="size-4" />
          Tambah Referensi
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
                placeholder="Cari referensi, tutorial, atau URL..."
              />
            </label>
            <span className="badge badge-ghost font-mono text-xs">
              {filtered.length} referensi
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
              <LibraryBig className="size-9 text-base-content/30 mx-auto" />
              <p className="font-semibold">Belum ada referensi belajar</p>
              <p className="text-xs text-base-content/60">
                Tambahkan tautan dokumentasi atau artikel untuk memperkaya
                tutorial.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="table">
                <thead>
                  <tr>
                    <th className="w-12">#</th>
                    <th>Tutorial</th>
                    <th>Judul Referensi</th>
                    <th>Tautan</th>
                    <th className="text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((item, i) => (
                    <tr key={item.id} className="hover:bg-base-300/40">
                      <th className="font-mono text-xs text-base-content/60">
                        {i + 1}
                      </th>
                      <td>
                        <span className="badge badge-accent badge-soft badge-sm capitalize">
                          {item.tutorial?.name || "-"}
                        </span>
                      </td>
                      <td className="font-semibold">{item.name}</td>
                      <td>
                        {(() => {
                          const safeHref = toSafeExternalUrl(item.link);
                          if (!safeHref) {
                            return (
                              <span className="text-xs text-error font-mono">
                                URL tidak valid
                              </span>
                            );
                          }
                          return (
                            <a
                              href={safeHref}
                              target="_blank"
                              rel="noopener noreferrer"
                              className="link link-primary inline-flex items-center gap-1 text-xs font-mono"
                            >
                              {formatHostname(safeHref)}
                              <ExternalLink className="size-3" />
                            </a>
                          );
                        })()}
                      </td>
                      <td>
                        <div className="flex items-center justify-end gap-1.5">
                          <Link
                            href={`/admin/tutorial-tambahan/update/${item.id}`}
                            className="btn btn-ghost btn-xs gap-1"
                          >
                            <Pencil className="size-3.5" />
                            Edit
                          </Link>
                          <button
                            type="button"
                            onClick={() => {
                              setSelectedId(item.id);
                              openModal("delete-resource-modal");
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
        id="delete-resource-modal"
        title="Hapus Referensi Belajar?"
        message="Tautan referensi ini akan dihapus dari daftar materi tambahan."
        confirmLabel="Ya, Hapus"
        clickAction={handleDelete}
      />
    </div>
  );
}
