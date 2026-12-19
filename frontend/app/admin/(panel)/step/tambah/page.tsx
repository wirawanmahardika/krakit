"use client";

import { Save } from "lucide-react";
import { useRouter } from "next/navigation";
import { type FormEvent, useEffect, useState } from "react";
import AdminFormShell from "@/components/admin/AdminFormShell";
import { adminApi, getErrorMessage } from "@/lib/api";
import {
  errorToast,
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import type { UserType } from "@/types/user";

export default function StepTambahPage() {
  const router = useRouter();
  const [users, setUsers] = useState<UserType[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getUsers(controller.signal)
      .then((data) => setUsers(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat daftar mahasiswa"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting) return;
    const formData = new FormData(e.currentTarget);
    const payload = {
      id_user: Number.parseInt(String(formData.get("id_user") || "0"), 10),
      name: String(formData.get("name") || "").trim(),
    };

    setSubmitting(true);
    const idToast = loadingToast("Menyimpan milestone step...");
    try {
      const msg = await adminApi.createStep(payload);
      loadingSuccessToast(idToast, msg || "Step berhasil ditambahkan");
      router.push("/admin/step");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menambahkan step")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Tambah Milestone Step"
      description="Tambahkan tahapan pengerjaan baru pada project mahasiswa."
      backHref="/admin/step"
      backLabel="Kembali ke Daftar Step"
    >
      {loading ? (
        <div className="space-y-4">
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-12 w-full" />
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4">
          <fieldset className="fieldset">
            <legend className="fieldset-legend">Mahasiswa</legend>
            <select
              name="id_user"
              className="select w-full bg-base-100"
              required
            >
              {users.map((u) => (
                <option key={u.id} value={u.id}>
                  @{u.username}
                </option>
              ))}
            </select>
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">Nama Milestone</legend>
            <input
              name="name"
              type="text"
              placeholder="Contoh: Setup Database & Migrasi"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <div className="flex justify-end pt-2">
            <button
              type="submit"
              disabled={submitting || users.length === 0}
              className="btn btn-primary gap-2"
            >
              {submitting ? (
                <span className="loading loading-spinner loading-sm" />
              ) : (
                <Save className="size-4" />
              )}
              Simpan Step
            </button>
          </div>
        </form>
      )}
    </AdminFormShell>
  );
}
