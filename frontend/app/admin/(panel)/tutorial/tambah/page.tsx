"use client";

import { Upload } from "lucide-react";
import { useRouter } from "next/navigation";
import { type FormEvent, useEffect, useState } from "react";
import AdminFormShell from "@/components/admin/AdminFormShell";
import { adminApi, getErrorMessage } from "@/lib/api";
import { formatFileSize } from "@/lib/format";
import {
  errorToast,
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import type { StepType } from "@/types/step";

const MAX_THUMBNAIL_BYTES = 5 * 1024 * 1024;
const MAX_VIDEO_BYTES = 100 * 1024 * 1024;
const ALLOWED_THUMB_TYPES = new Set(["image/png", "image/jpeg", "image/webp"]);
const ALLOWED_VIDEO_TYPES = new Set([
  "video/mp4",
  "video/webm",
  "video/quicktime",
]);

export default function TutorialTambahPage() {
  const router = useRouter();
  const [steps, setSteps] = useState<StepType[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [thumbInfo, setThumbInfo] = useState("");
  const [videoInfo, setVideoInfo] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    adminApi
      .getSteps(controller.signal)
      .then((data) => setSteps(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat daftar step"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, []);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting) return;
    const formData = new FormData(e.currentTarget);

    const thumb = formData.get("thumbnail");
    if (thumb instanceof File) {
      if (thumb.size > MAX_THUMBNAIL_BYTES) {
        errorToast("Ukuran thumbnail maksimal 5 MB");
        return;
      }
      if (thumb.type && !ALLOWED_THUMB_TYPES.has(thumb.type)) {
        errorToast("Thumbnail harus berformat PNG, JPG, atau WebP");
        return;
      }
    }

    const video = formData.get("video");
    if (video instanceof File) {
      if (video.size > MAX_VIDEO_BYTES) {
        errorToast("Ukuran video maksimal 100 MB");
        return;
      }
      if (video.type && !ALLOWED_VIDEO_TYPES.has(video.type)) {
        errorToast("Video harus berformat MP4, WebM, atau MOV");
        return;
      }
    }

    setSubmitting(true);
    const idToast = loadingToast("Mengunggah video & thumbnail...");
    try {
      const msg = await adminApi.createTutorial(formData);
      loadingSuccessToast(idToast, msg || "Tutorial berhasil diunggah");
      router.push("/admin/tutorial");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal mengunggah tutorial")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Upload Video Tutorial"
      description="Unggah video penjelasan khusus beserta thumbnail untuk milestone terkait."
      backHref="/admin/tutorial"
      backLabel="Kembali ke Daftar Tutorial"
    >
      {loading ? (
        <div className="space-y-4">
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-12 w-full" />
          <div className="skeleton h-28 w-full" />
        </div>
      ) : (
        <form
          onSubmit={handleSubmit}
          encType="multipart/form-data"
          className="space-y-4"
        >
          <fieldset className="fieldset">
            <legend className="fieldset-legend">Milestone Step</legend>
            <select
              name="id_step"
              className="select w-full bg-base-100"
              required
            >
              {steps.map((s) => (
                <option key={s.id} value={s.id}>
                  #{s.id} — {s.name}
                  {s.user?.username ? ` (@${s.user.username})` : ""}
                </option>
              ))}
            </select>
          </fieldset>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">Judul Tutorial</legend>
            <input
              name="name"
              type="text"
              placeholder="Contoh: Implementasi JWT Auth Middleware"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <div className="grid sm:grid-cols-2 gap-4">
            <fieldset className="fieldset">
              <legend className="fieldset-legend">Thumbnail (Gambar)</legend>
              <input
                name="thumbnail"
                type="file"
                accept="image/png,image/jpeg,image/webp"
                className="file-input w-full bg-base-100"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  setThumbInfo(
                    file ? `${file.name} (${formatFileSize(file.size)})` : ""
                  );
                }}
                required
              />
              {thumbInfo && (
                <p className="label text-xs text-accent font-mono truncate">
                  {thumbInfo}
                </p>
              )}
            </fieldset>

            <fieldset className="fieldset">
              <legend className="fieldset-legend">Video (MP4)</legend>
              <input
                name="video"
                type="file"
                accept="video/mp4,video/webm,video/quicktime"
                className="file-input w-full bg-base-100"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  setVideoInfo(
                    file ? `${file.name} (${formatFileSize(file.size)})` : ""
                  );
                }}
                required
              />
              {videoInfo && (
                <p className="label text-xs text-accent font-mono truncate">
                  {videoInfo}
                </p>
              )}
            </fieldset>
          </div>

          <fieldset className="fieldset">
            <legend className="fieldset-legend">Deskripsi Materi</legend>
            <textarea
              name="description"
              rows={4}
              placeholder="Ringkasan poin-poin penting yang dibahas dalam video..."
              className="textarea w-full bg-base-100"
              required
            />
          </fieldset>

          <div className="flex justify-end pt-2">
            <button
              type="submit"
              disabled={submitting || steps.length === 0}
              className="btn btn-primary gap-2"
            >
              {submitting ? (
                <span className="loading loading-spinner loading-sm" />
              ) : (
                <Upload className="size-4" />
              )}
              Unggah Tutorial
            </button>
          </div>
        </form>
      )}
    </AdminFormShell>
  );
}
