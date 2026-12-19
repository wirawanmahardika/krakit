"use client";

import axios from "axios";
import { type FormEvent, useEffect, useState } from "react";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import type { UserType } from "@/types/user";

export default function StepTambahPage() {
  const [users, setUsers] = useState<UserType[]>([]);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/users")
      .then((res) => {
        setUsers(res.data.data || []);
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const tambahStep = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const body = {
      id_user: parseInt(String(formData.get("id_user") || "0"), 10),
      name: String(formData.get("name") || ""),
    };

    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.post("/admin/step", body);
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
    <div className="flex flex-col items-center justify-center h-full gap-y-9">
      <h3 className="text-3xl font-bold">Tambah Step</h3>
      <form
        onSubmit={tambahStep}
        className="flex flex-col items-center w-2/5 gap-y-4"
      >
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">ID User</label>
          <select
            name="id_user"
            className="select w-full"
            autoComplete="off"
            required
          >
            {users.map((u) => (
              <option key={u.id} value={u.id}>
                {u.username}
              </option>
            ))}
          </select>
        </div>
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Name</label>
          <input
            name="name"
            type="text"
            className="input w-full"
            autoComplete="off"
            required
          />
        </div>

        <button type="submit" className="btn btn-accent">
          Submit
        </button>
      </form>
    </div>
  );
}
