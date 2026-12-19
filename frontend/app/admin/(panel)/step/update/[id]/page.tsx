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
import type { StepType } from "@/types/step";

export default function StepUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [step, setStep] = useState<StepType | null>(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();
    adminApi
      .getStep(id, controller.signal)
      .then((data) => setStep(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data step"));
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
      status: formData.get("status") === "true",
    };

    setSubmitting(true);
    const idToast = loadingToast("Memperbarui milestone step...");
    try {
      const msg = await adminApi.updateStep(id, payload);
      loadingSuccessToast(idToast, msg || "Step berhasil diperbarui");
      router.push("/admin/step");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal memperbarui step")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Edit Milestone Step"
      description="Ubah nama milestone atau perbarui status penyelesaiannya."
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
            <legend className="fieldset-legend">Nama Milestone</legend>
            <input
              defaultValue={step?.name}
              name="name"
              type="text"
              className="input w-full bg-base-100"
              required
            />
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">Status Pengerjaan</legend>
            {step && (
              <select
                defaultValue={step.status ? "true" : "false"}
                name="status"
                className="select w-full bg-base-100"
              >
                <option value="false">Belum Selesai (Proses)</option>
                <option value="true">Selesai</option>
              </select>
            )}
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
