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
import type { TutorialType } from "@/types/tutorial";

export default function TutorialTambahanTambahPage() {
  const router = useRouter();
  const [tutorials, setTutorials] = useState<TutorialType[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getTutorials(controller.signal)
      .then((data) => setTutorials(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat daftar tutorial"));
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
      id_tutorial: Number.parseInt(
        String(formData.get("id_tutorial") || "0"),
        10
      ),
      name: String(formData.get("name") || "").trim(),
      link: String(formData.get("link") || "").trim(),
    };

    setSubmitting(true);
    const idToast = loadingToast("Menyimpan referensi belajar...");
    try {
      const msg = await adminApi.createResource(payload);
      loadingSuccessToast(idToast, msg || "Referensi berhasil ditambahkan");
      router.push("/admin/tutorial-tambahan");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal menambahkan referensi")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Tambah Referensi Belajar"
      description="Tautkan dokumentasi resmi atau bacaan tambahan pada video tutorial."
      backHref="/admin/tutorial-tambahan"
      backLabel="Kembali ke Daftar Referensi"
    >
      {loading ? (
        <div className="space-y-4">
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-12 w-full" />
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4">
          <fieldset className="fieldset">
            <legend className="fieldset-legend">Video Tutorial</legend>
            <select
              name="id_tutorial"
              className="select w-full bg-base-100"
              required
            >
              {tutorials.map((t) => (
                <option key={t.id} value={t.id}>
                  #{t.id} — {t.name}
                </option>
              ))}
            </select>
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">Judul Referensi</legend>
            <input
              name="name"
              type="text"
              placeholder="Contoh: Dokumentasi Resmi Next.js App Router"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">URL Tautan</legend>
            <input
              name="link"
              type="url"
              placeholder="https://nextjs.org/docs"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <div className="flex justify-end pt-2">
            <button
              type="submit"
              disabled={submitting || tutorials.length === 0}
              className="btn btn-primary gap-2"
            >
              {submitting ? (
                <span className="loading loading-spinner loading-sm" />
              ) : (
                <Save className="size-4" />
              )}
              Simpan Referensi
            </button>
          </div>
        </form>
      )}
    </AdminFormShell>
  );
}
