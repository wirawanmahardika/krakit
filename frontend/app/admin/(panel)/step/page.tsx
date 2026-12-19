"use client";

import axios from "axios";
import dayjs from "dayjs";
import Link from "next/link";
import { useEffect, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { stepReducer } from "@/hooks/reducers/stepReducer";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { defaultStep } from "@/types/step";

export default function StepInfoPage() {
  const [steps, dispatch] = useReducer(stepReducer, []);
  const [idStep, setIdStep] = useState(0);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/steps")
      .then((res) => {
        dispatch({ type: "isi", payload: res.data.data || [] });
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const hapusStep = (id: number) => async () => {
    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.delete("/admin/step/" + id);
      dispatch({ type: "hapus", payload: [{ ...defaultStep, id }] });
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
      <h2 className="text-3xl font-semibold">Steps Info</h2>
      <Link href="/admin/step/tambah" className="btn btn-info w-fit">
        Tambah
      </Link>
      <ModalConfirmation
        id="step-modal"
        message="Yakin ingin menghapus step?"
        clickAction={hapusStep(idStep)}
      />

      <div className="overflow-x-auto mt-4">
        <table className="table table-zebra">
          <thead>
            <tr>
              <th>#</th>
              <th>User</th>
              <th>Nama</th>
              <th>Status</th>
              <th>Dibuat Pada</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {steps.map((s, i) => (
              <tr key={s.id}>
                <th>{i + 1}</th>
                <td>{s.user?.username}</td>
                <td>{s.name}</td>
                <td>{s.status ? "Selesai" : "Belum Selesai"}</td>
                <td>{dayjs(s.created_at).format("DD MMMM YYYY HH:mm")}</td>
                <td className="space-x-4">
                  <button
                    onClick={() => {
                      openModal("step-modal");
                      setIdStep(s.id);
                    }}
                    className="btn btn-error"
                  >
                    Hapus
                  </button>
                  <Link
                    href={`/admin/step/update/${s.id}`}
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
