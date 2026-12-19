"use client";

import axios from "axios";
import dayjs from "dayjs";
import Link from "next/link";
import { useEffect, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { tutorialReducer } from "@/hooks/reducers/tutorialReducer";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { defaultTutorial } from "@/types/tutorial";

export default function TutorialInfoPage() {
  const [tutorials, dispatch] = useReducer(tutorialReducer, []);
  const [idTutorial, setIdTutorial] = useState(0);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/tutorials")
      .then((res) => {
        dispatch({ type: "isi", payload: res.data.data || [] });
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const hapusTutorial = (id: number) => async () => {
    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.delete("/admin/tutorial/" + id);
      dispatch({ type: "hapus", payload: [{ ...defaultTutorial, id }] });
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
      <h2 className="text-3xl font-semibold">Tutorials Info</h2>
      <Link href="/admin/tutorial/tambah" className="btn btn-info w-fit">
        Tambah
      </Link>
      <ModalConfirmation
        id="tutorial-modal"
        message="Yakin ingin menghapus tutorial?"
        clickAction={hapusTutorial(idTutorial)}
      />

      <div className="overflow-x-auto mt-4">
        <table className="table table-zebra">
          <thead>
            <tr>
              <th>#</th>
              <th>Step</th>
              <th>Nama</th>
              <th>Dibuat Pada</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {tutorials.map((t, i) => (
              <tr key={t.id}>
                <th>{i + 1}</th>
                <td>{t.step?.name}</td>
                <td>{t.name}</td>
                <td>{dayjs(t.created_at).toISOString()}</td>
                <td className="space-x-4">
                  <button
                    onClick={() => {
                      openModal("tutorial-modal");
                      setIdTutorial(t.id);
                    }}
                    className="btn btn-error"
                  >
                    Hapus
                  </button>
                  <Link
                    href={`/admin/tutorial/update/${t.id}`}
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
