"use client";

import { Eye, EyeOff, Save } from "lucide-react";
import { useParams, useRouter } from "next/navigation";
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

export default function UserUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [user, setUser] = useState<UserType | null>(null);
  const [loading, setLoading] = useState(true);
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();
    adminApi
      .getUser(id, controller.signal)
      .then((data) => setUser(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data mahasiswa"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, [id]);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting || !id) return;
    const formData = new FormData(e.currentTarget);
    const rawPassword = String(formData.get("password") || "");
    const payload: { username: string; password?: string } = {
      username: String(formData.get("username") || "").trim(),
    };
    if (rawPassword.length > 0) {
      payload.password = rawPassword;
    }

    setSubmitting(true);
    const idToast = loadingToast("Memperbarui akun mahasiswa...");
    try {
      const msg = await adminApi.updateUser(id, payload);
      loadingSuccessToast(idToast, msg || "Akun mahasiswa berhasil diperbarui");
      router.push("/admin/user");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal memperbarui mahasiswa")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Edit Akun Mahasiswa"
      description="Perbarui username atau password mahasiswa."
      backHref="/admin/user"
      backLabel="Kembali ke Daftar Mahasiswa"
    >
      {loading ? (
        <div className="space-y-4">
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-12 w-full" />
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4">
          <fieldset className="fieldset">
            <legend className="fieldset-legend">Username</legend>
            <input
              defaultValue={user?.username}
              name="username"
              type="text"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">
              Password Baru (Opsional)
            </legend>
            <label className="input w-full bg-base-100">
              <input
                name="password"
                type={showPassword ? "text" : "password"}
                placeholder="Kosongkan jika tidak ingin mengubah password"
                minLength={8}
                maxLength={72}
                autoComplete="new-password"
              />
              <button
                type="button"
                onClick={() => setShowPassword((p) => !p)}
                className="btn btn-ghost btn-xs btn-circle"
                aria-label="Toggle password"
              >
                {showPassword ? (
                  <EyeOff className="size-4" />
                ) : (
                  <Eye className="size-4" />
                )}
              </button>
            </label>
          </fieldset>

          <div className="flex justify-end pt-2">
            <button
              type="submit"
              disabled={submitting}
              className="btn btn-primary gap-2"
            >
              {submitting ? (
                <span className="loading loading-spinner loading-sm" />
              ) : (
                <Save className="size-4" />
              )}
              Simpan Perubahan
            </button>
          </div>
        </form>
      )}
    </AdminFormShell>
  );
}
