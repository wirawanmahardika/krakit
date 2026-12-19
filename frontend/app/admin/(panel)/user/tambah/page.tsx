"use client";

import axios from "axios";
import type { FormEvent } from "react";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";

export default function UserTambahPage() {
  const tambahUser = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const body = {
      username: String(formData.get("username") || ""),
      password: String(formData.get("password") || ""),
    };

    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.post("/admin/user", body);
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
      <h3 className="text-3xl font-bold">Tambah User</h3>
      <form
        onSubmit={tambahUser}
        className="flex flex-col items-center w-2/5 gap-y-4"
      >
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Username</label>
          <input
            name="username"
            type="text"
            className="input w-full"
            autoComplete="off"
            required
          />
        </div>

        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Password</label>
          <input
            name="password"
            type="password"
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
