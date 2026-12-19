"use client";

import { Save } from "lucide-react";
import { useParams, useRouter } from "next/navigation";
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
import type { TutorialType } from "@/types/tutorial";

const MAX_THUMBNAIL_BYTES = 5 * 1024 * 1024;
const MAX_VIDEO_BYTES = 100 * 1024 * 1024;
const ALLOWED_THUMB_TYPES = new Set(["image/png", "image/jpeg", "image/webp"]);
const ALLOWED_VIDEO_TYPES = new Set([
  "video/mp4",
  "video/webm",
  "video/quicktime",
]);

export default function TutorialUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [tutorial, setTutorial] = useState<TutorialType | null>(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [thumbInfo, setThumbInfo] = useState("");
  const [videoInfo, setVideoInfo] = useState("");

  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();
    adminApi
      .getTutorial(id, controller.signal)
      .then((data) => setTutorial(data))
      .catch((err) => {
        if ((err as Error).name !== "AbortError") {
          errorToast(getErrorMessage(err, "Gagal memuat data tutorial"));
        }
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, [id]);

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (submitting || !id) return;
    const formData = new FormData(e.currentTarget);

    const thumb = formData.get("thumbnail");
    if (thumb instanceof File && thumb.size > 0) {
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
    if (video instanceof File && video.size > 0) {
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
    const idToast = loadingToast("Memperbarui video tutorial...");
    try {
      const msg = await adminApi.updateTutorial(id, formData);
      loadingSuccessToast(idToast, msg || "Tutorial berhasil diperbarui");
      router.push("/admin/tutorial");
    } catch (error) {
      loadingErrorToast(
        idToast,
        getErrorMessage(error, "Gagal memperbarui tutorial")
      );
      setSubmitting(false);
    }
  };

  return (
    <AdminFormShell
      title="Edit Video Tutorial"
      description="Perbarui judul, deskripsi, atau ganti file media jika diperlukan."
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
            <legend className="fieldset-legend">Judul Tutorial</legend>
            <input
              defaultValue={tutorial?.name}
              name="name"
              type="text"
              className="input w-full bg-base-100"
              autoComplete="off"
              required
            />
          </fieldset>

          <div className="grid sm:grid-cols-2 gap-4">
            <fieldset className="fieldset">
              <legend className="fieldset-legend">
                Ganti Thumbnail (Opsional)
              </legend>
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
              />
              {thumbInfo && (
                <p className="label text-xs text-accent font-mono truncate">
                  {thumbInfo}
                </p>
              )}
            </fieldset>

            <fieldset className="fieldset">
              <legend className="fieldset-legend">
                Ganti Video (Opsional)
              </legend>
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
              defaultValue={tutorial?.description}
              name="description"
              rows={4}
              className="textarea w-full bg-base-100"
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
