"use client";

import { Eye, EyeOff, Pencil, Plus, Search, Trash2, Users } from "lucide-react";
import Link from "next/link";
import { useEffect, useMemo, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { userReducer } from "@/hooks/reducers/userReducer";
import { adminApi, getErrorMessage } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import {
  errorToast,
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { defaultUser } from "@/types/user";

export default function UserInfoPage() {
  const [users, dispatch] = useReducer(userReducer, []);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState("");
  const [selectedId, setSelectedId] = useState(0);
  const [revealedIds, setRevealedIds] = useState<Record<number, boolean>>({});

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getUsers(controller.signal)
      .then((data) => dispatch({ type: "isi", payload: data }))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data mahasiswa"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return users;
    return users.filter((u) => u.username.toLowerCase().includes(q));
  }, [users, query]);

  const toggleReveal = (id: number) => {
    setRevealedIds((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const handleDelete = async () => {
    if (!selectedId) return;
    const idToast = loadingToast("Menghapus akun mahasiswa...");
    try {
      const msg = await adminApi.deleteUser(selectedId);
      dispatch({ type: "hapus", payload: [{ ...defaultUser, id: selectedId }] });
      loadingSuccessToast(idToast, msg || "User berhasil dihapus");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menghapus mahasiswa")
      );
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            Manajemen Mahasiswa
          </h1>
          <p className="text-sm text-base-content/70">
            Kelola akun akses dashboard belajar mahasiswa.
          </p>
        </div>
        <Link href="/admin/user/tambah" className="btn btn-primary gap-1.5 w-fit">
          <Plus className="size-4" />
          Tambah Mahasiswa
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
                placeholder="Cari username mahasiswa..."
              />
            </label>
            <span className="badge badge-ghost font-mono text-xs">
              {filtered.length} akun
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
              <Users className="size-9 text-base-content/30 mx-auto" />
              <p className="font-semibold">Tidak ada data mahasiswa</p>
              <p className="text-xs text-base-content/60">
                Tambahkan akun mahasiswa baru atau ubah kata kunci pencarian.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="table">
                <thead>
                  <tr>
                    <th className="w-12">#</th>
                    <th>Username</th>
                    <th>Password</th>
                    <th>Dibuat Pada</th>
                    <th className="text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((user, i) => {
                    const isVisible = Boolean(revealedIds[user.id]);
                    return (
                      <tr key={user.id} className="hover:bg-base-300/40">
                        <th className="font-mono text-xs text-base-content/60">
                          {i + 1}
                        </th>
                        <td className="font-semibold">{user.username}</td>
                        <td>
                          <div className="flex items-center gap-2 font-mono text-xs">
                            <span>
                              {isVisible ? user.password : "••••••••"}
                            </span>
                            <button
                              type="button"
                              onClick={() => toggleReveal(user.id)}
                              className="btn btn-ghost btn-xs btn-circle"
                              aria-label={
                                isVisible
                                  ? "Sembunyikan password"
                                  : "Tampilkan password"
                              }
                            >
                              {isVisible ? (
                                <EyeOff className="size-3.5" />
                              ) : (
                                <Eye className="size-3.5" />
                              )}
                            </button>
                          </div>
                        </td>
                        <td className="text-xs text-base-content/70">
                          {formatDateTime(user.created_at)}
                        </td>
                        <td>
                          <div className="flex items-center justify-end gap-1.5">
                            <Link
                              href={`/admin/user/update/${user.id}`}
                              className="btn btn-ghost btn-xs gap-1"
                            >
                              <Pencil className="size-3.5" />
                              Edit
                            </Link>
                            <button
                              type="button"
                              onClick={() => {
                                setSelectedId(user.id);
                                openModal("delete-user-modal");
                              }}
                              className="btn btn-ghost btn-xs text-error gap-1"
                            >
                              <Trash2 className="size-3.5" />
                              Hapus
                            </button>
                          </div>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      <ModalConfirmation
        id="delete-user-modal"
        title="Hapus Akun Mahasiswa?"
        message="Akun yang dihapus tidak dapat dikembalikan. Pastikan tidak ada step yang masih berelasi."
        confirmLabel="Ya, Hapus"
        clickAction={handleDelete}
      />
    </div>
  );
}
