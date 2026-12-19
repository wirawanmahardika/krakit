"use client";

import { Save } from "lucide-react";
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
import type { TutorialTambahanType } from "@/types/tutorialTambahan";

export default function TutorialTambahanUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [resource, setResource] = useState<TutorialTambahanType | null>(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();
    adminApi
      .getResource(id, controller.signal)
      .then((data) => setResource(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data referensi"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, [id]);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting || !id) return;
    const formData = new FormData(e.currentTarget);
    const payload = {
      name: String(formData.get("name") || "").trim(),
      link: String(formData.get("link") || "").trim(),
    };

    setSubmitting(true);
    const idToast = loadingToast("Memperbarui referensi belajar...");
    try {
      const msg = await adminApi.updateResource(id, payload);
      loadingSuccessToast(idToast, msg || "Referensi berhasil diperbarui");
      router.push("/admin/tutorial-tambahan");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal memperbarui referensi")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Edit Referensi Belajar"
      description="Perbarui judul atau URL tautan referensi."
      backHref="/admin/tutorial-tambahan"
      backLabel="Kembali ke Daftar Referensi"
    >
      {loading ? (
        <div className="space-y-4">
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-12 w-full" />
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4">
          <fieldset className="fieldset">
            <legend className="fieldset-legend">Judul Referensi</legend>
            <input
              defaultValue={resource?.name}
              name="name"
              type="text"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">URL Tautan</legend>
            <input
              defaultValue={resource?.link}
              name="link"
              type="url"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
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
