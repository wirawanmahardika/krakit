"use client";

import { AlertTriangle } from "lucide-react";

export default function ModalConfirmation({
  id,
  title = "Konfirmasi Tindakan",
  message,
  confirmLabel = "Ya, Lanjutkan",
  confirmClassName = "btn-error",
  clickAction,
}: {
  id: string;
  title?: string;
  message: string;
  confirmLabel?: string;
  confirmClassName?: string;
  clickAction: () => void;
}) {
  return (
    <dialog id={id} className="modal modal-bottom sm:modal-middle">
      <div className="modal-box border border-base-300">
        <div className="flex items-start gap-3">
          <div className="p-2.5 rounded-xl bg-error/15 text-error shrink-0">
            <AlertTriangle className="size-5" />
          </div>
          <div className="space-y-1">
            <h3 className="font-bold text-lg">{title}</h3>
            <p className="text-sm text-base-content/75">{message}</p>
          </div>
        </div>
        <div className="modal-action">
          <form method="dialog" className="flex items-center gap-2">
            <button className="btn btn-ghost">Batal</button>
            <button
              onClick={clickAction}
              className={`btn ${confirmClassName}`}
            >
              {confirmLabel}
            </button>
          </form>
        </div>
      </div>
      <form method="dialog" className="modal-backdrop">
        <button>tutup</button>
      </form>
    </dialog>
  );
}

export function openModal(id: string) {
  const modal = document.getElementById(id) as HTMLDialogElement | null;
  if (modal) {
    modal.showModal();
  }
}
