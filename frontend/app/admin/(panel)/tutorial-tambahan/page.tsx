"use client";

import axios from "axios";
import Link from "next/link";
import { useEffect, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { tutorialTambahanReducer } from "@/hooks/reducers/tutorialTambahanReducer";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { defaultTutorialTambahan } from "@/types/tutorialTambahan";

export default function TutorialTambahanInfoPage() {
  const [tutorialTambahan, dispatch] = useReducer(tutorialTambahanReducer, []);
  const [idTutorialTambahan, setIdTutorialTambahan] = useState(0);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/tutorial-tambahans")
      .then((res) => {
        dispatch({ type: "isi", payload: res.data.data || [] });
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const hapusTutorialTambahan = (id: number) => async () => {
    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.delete("/admin/tutorial-tambahan/" + id);
      dispatch({
        type: "hapus",
        payload: [{ ...defaultTutorialTambahan, id }],
      });
      loadingSuccessToast(idToast, res.data);
    } catch (error: unknown) {
      const message =
        axios.isAxiosError(error) && typeof error.response?.data === "string"
          ? error.response.data
          : "something went wrong, segera hubungi backend";
      loadingErrorToast(idToast, message);
      console.log(error);
    }
  };

  return (
    <div className="flex flex-col gap-y-3">
      <h2 className="text-3xl font-semibold">Tutorial Tambahan Info</h2>
      <Link href="/admin/tutorial-tambahan/tambah" className="btn btn-info w-fit">
        Tambah
      </Link>
      <ModalConfirmation
        id="tutorial-tambahan-info"
        message="Yakin ingin menghapus tutorial tambahan tersebut?"
        clickAction={hapusTutorialTambahan(idTutorialTambahan)}
      />

      <div className="overflow-x-auto mt-4">
        <table className="table table-zebra">
          <thead>
            <tr>
              <th>#</th>
              <th>Tutorial</th>
              <th>Nama</th>
              <th>Link</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {tutorialTambahan.map((t, i) => (
              <tr key={t.id}>
                <td>{i + 1}</td>
                <td>{t.tutorial?.name}</td>
                <td>{t.name}</td>
                <td>
                  <a
                    className="hover:text-blue-600 underline underline-offset-2"
                    href={t.link}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {t.link}
                  </a>
                </td>
                <td className="space-x-4">
                  <button
                    onClick={() => {
                      openModal("tutorial-tambahan-info");
                      setIdTutorialTambahan(t.id);
                    }}
                    className="btn btn-error"
                  >
                    Hapus
                  </button>
                  <Link
                    href={`/admin/tutorial-tambahan/update/${t.id}`}
                    className="btn btn-accent"
                  >
                    Edit
                  </Link>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
