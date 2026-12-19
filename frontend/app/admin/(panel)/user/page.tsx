"use client";

import axios from "axios";
import dayjs from "dayjs";
import Link from "next/link";
import { useEffect, useReducer, useState } from "react";
import ModalConfirmation, { openModal } from "@/components/admin/Modal";
import { userReducer } from "@/hooks/reducers/userReducer";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import { defaultUser } from "@/types/user";

export default function UserInfoPage() {
  const [users, dispatch] = useReducer(userReducer, []);
  const [idUser, setIdUser] = useState(0);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/users")
      .then((res) => {
        dispatch({ type: "isi", payload: res.data.data || [] });
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const hapusUser = (id: number) => async () => {
    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.delete("/admin/user/" + id);
      dispatch({ type: "hapus", payload: [{ ...defaultUser, id }] });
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
      <h2 className="text-3xl font-semibold">User Info</h2>
      <Link href="/admin/user/tambah" className="btn btn-info w-fit">
        Tambah
      </Link>
      <ModalConfirmation
        id="user-info"
        message="Yakin ingin menghapus user?"
        clickAction={hapusUser(idUser)}
      />

      <div className="overflow-x-auto mt-4">
        <table className="table table-zebra">
          <thead>
            <tr>
              <th>#</th>
              <th>Username</th>
              <th>Password</th>
              <th>Dibuat Pada</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {users.map((s, i) => (
              <tr key={s.id}>
                <th>{i + 1}</th>
                <td>{s.username}</td>
                <td>{s.password}</td>
                <td>{dayjs(s.created_at).toISOString()}</td>
                <td className="space-x-4">
                  <button
                    onClick={() => {
                      openModal("user-info");
                      setIdUser(s.id);
                    }}
                    className="btn btn-error"
                  >
                    Hapus
                  </button>
                  <Link
                    href={`/admin/user/update/${s.id}`}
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
