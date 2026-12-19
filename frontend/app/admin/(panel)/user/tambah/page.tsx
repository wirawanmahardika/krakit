"use client";

import { Eye, EyeOff, Save } from "lucide-react";
import { useRouter } from "next/navigation";
import { type FormEvent, useState } from "react";
import AdminFormShell from "@/components/admin/AdminFormShell";
import { adminApi, getErrorMessage } from "@/lib/api";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";

export default function UserTambahPage() {
  const router = useRouter();
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting) return;
    const formData = new FormData(e.currentTarget);
    const payload = {
      username: String(formData.get("username") || "").trim(),
      password: String(formData.get("password") || ""),
    };

    setSubmitting(true);
    const idToast = loadingToast("Menyimpan akun mahasiswa...");
    try {
      const msg = await adminApi.createUser(payload);
      loadingSuccessToast(idToast, msg || "Akun mahasiswa berhasil dibuat");
      router.push("/admin/user");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menambahkan mahasiswa")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Tambah Akun Mahasiswa"
      description="Buat kredensial baru agar mahasiswa bisa memantau progress dan menonton video tutorial."
      backHref="/admin/user"
      backLabel="Kembali ke Daftar Mahasiswa"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        <fieldset className="fieldset">
          <legend className="fieldset-legend">Username</legend>
          <input
            name="username"
            type="text"
            placeholder="Contoh: budi_santoso"
            className="input w-full bg-base-100"
            autoComplete="off"
            required
          />
        </fieldset>

        <fieldset className="fieldset">
          <legend className="fieldset-legend">Password</legend>
          <label className="input w-full bg-base-100">
            <input
              name="password"
              type={showPassword ? "text" : "password"}
              placeholder="Minimal 8 karakter"
              minLength={8}
              maxLength={72}
              autoComplete="new-password"
              required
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
            Simpan Akun
          </button>
        </div>
      </form>
    </AdminFormShell>
  );
}
