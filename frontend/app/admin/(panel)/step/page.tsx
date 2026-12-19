"use client";

import { Footprints, Pencil, Plus, Search, Trash2 } from "lucide-react";
import Link from "next/link";
import { useEffect, useMemo, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { stepReducer } from "@/hooks/reducers/stepReducer";
import { adminApi, getErrorMessage } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import {
  errorToast,
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
  successToast,
} from "@/lib/toast";
import { defaultStep, type StepType } from "@/types/step";

type FilterStatus = "all" | "done" | "pending";

export default function StepInfoPage() {
  const [steps, dispatch] = useReducer(stepReducer, []);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState<FilterStatus>("all");
  const [selectedId, setSelectedId] = useState(0);
  const [togglingId, setTogglingId] = useState<number | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getSteps(controller.signal)
      .then((data) => dispatch({ type: "isi", payload: data }))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data milestone"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return steps.filter((s) => {
      if (statusFilter === "done" && !s.status) return false;
      if (statusFilter === "pending" && s.status) return false;
      if (!q) return true;
      return (
        s.name.toLowerCase().includes(q) ||
        (s.user?.username || "").toLowerCase().includes(q)
      );
    });
  }, [steps, query, statusFilter]);

  const handleToggleStatus = async (step: StepType) => {
    const nextStatus = !step.status;
    setTogglingId(step.id);
    const updatedList = steps.map((item) =>
      item.id === step.id ? { ...item, status: nextStatus } : item
    );
    dispatch({ type: "isi", payload: updatedList });

    try {
      await adminApi.updateStep(step.id, { status: nextStatus });
      successToast(
        `Status "${step.name}" diubah ke ${nextStatus ? "Selesai" : "Belum Selesai"}`
      );
    } catch (error) {
      dispatch({ type: "isi", payload: steps });
      errorToast(getErrorMessage(error, "Gagal memperbarui status step"));
    } finally {
      setTogglingId(null);
    }
  };

  const handleDelete = async () => {
    if (!selectedId) return;
    const idToast = loadingToast("Menghapus milestone...");
    try {
      const msg = await adminApi.deleteStep(selectedId);
      dispatch({ type: "hapus", payload: [{ ...defaultStep, id: selectedId }] });
      loadingSuccessToast(idToast, msg || "Milestone berhasil dihapus");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menghapus milestone")
      );
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            Milestone Steps
          </h1>
          <p className="text-sm text-base-content/70">
            Atur tahapan project mahasiswa dan ubah status selesai langsung dari
            tabel.
          </p>
        </div>
        <Link href="/admin/step/tambah" className="btn btn-primary gap-1.5 w-fit">
          <Plus className="size-4" />
          Tambah Step
        </Link>
      </div>

      <div className="card bg-base-200 border border-base-300">
        <div className="card-body p-4 sm:p-6 gap-4">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <label className="input input-sm bg-base-100 w-full sm:w-72">
              <Search className="size-4 text-base-content/50" />
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Cari step atau username..."
              />
            </label>

            <div className="flex items-center gap-3">
              <div role="tablist" className="tabs tabs-box bg-base-100 p-1">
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
                    className={`tab tab-xs sm:tab-sm ${
                      statusFilter === tab.value ? "tab-active" : ""
                    }`}
                  >
                    {tab.label}
                  </button>
                ))}
              </div>
              <span className="badge badge-ghost font-mono text-xs hidden sm:inline-flex">
                {filtered.length} step
              </span>
            </div>
          </div>

          {loading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="skeleton h-12 w-full rounded-lg" />
              ))}
            </div>
          ) : filtered.length === 0 ? (
            <div className="py-12 text-center space-y-2">
              <Footprints className="size-9 text-base-content/30 mx-auto" />
              <p className="font-semibold">Tidak ada milestone ditemukan</p>
              <p className="text-xs text-base-content/60">
                Tambahkan milestone baru atau ubah filter pencarian.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="table">
                <thead>
                  <tr>
                    <th className="w-12">#</th>
                    <th>Mahasiswa</th>
                    <th>Nama Milestone</th>
                    <th>Status</th>
                    <th>Dibuat Pada</th>
                    <th className="text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((step, i) => (
                    <tr key={step.id} className="hover:bg-base-300/40">
                      <th className="font-mono text-xs text-base-content/60">
                        {i + 1}
                      </th>
                      <td>
                        <span className="badge badge-ghost badge-sm font-mono">
                          @{step.user?.username || "-"}
                        </span>
                      </td>
                      <td className="font-semibold">{step.name}</td>
                      <td>
                        <label className="inline-flex items-center gap-2 cursor-pointer">
                          <input
                            type="checkbox"
                            className="toggle toggle-success toggle-sm"
                            checked={step.status}
                            disabled={togglingId === step.id}
                            onChange={() => handleToggleStatus(step)}
                            aria-label={`Ubah status ${step.name}`}
                          />
                          <span
                            className={`text-xs font-medium ${
                              step.status ? "text-success" : "text-warning"
                            }`}
                          >
                            {step.status ? "Selesai" : "Proses"}
                          </span>
                        </label>
                      </td>
                      <td className="text-xs text-base-content/70">
                        {formatDateTime(step.created_at)}
                      </td>
                      <td>
                        <div className="flex items-center justify-end gap-1.5">
                          <Link
                            href={`/admin/step/update/${step.id}`}
                            className="btn btn-ghost btn-xs gap-1"
                          >
                            <Pencil className="size-3.5" />
                            Edit
                          </Link>
                          <button
                            type="button"
                            onClick={() => {
                              setSelectedId(step.id);
                              openModal("delete-step-modal");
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
        id="delete-step-modal"
        title="Hapus Milestone Step?"
        message="Pastikan tidak ada video tutorial yang masih terhubung dengan step ini."
        confirmLabel="Ya, Hapus"
        clickAction={handleDelete}
      />
    </div>
  );
}
