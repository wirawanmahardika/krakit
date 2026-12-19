"use client";

import axios from "axios";
import { type FormEvent, useEffect, useState } from "react";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import type { TutorialType } from "@/types/tutorial";

export default function TutorialTambahanTambahPage() {
  const [tutorials, setTutorials] = useState<TutorialType[]>([]);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/tutorials")
      .then((res) => {
        setTutorials(res.data.data || []);
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const tambahTutorialTambahan = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const body = {
      id_tutorial: parseInt(String(formData.get("id_tutorial") || "0"), 10),
      name: String(formData.get("name") || ""),
      link: String(formData.get("link") || ""),
    };

    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.post("/admin/tutorial-tambahan", body);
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
      <h3 className="text-3xl font-bold">Tambah Tutorial Tambahan</h3>
      <form
        onSubmit={tambahTutorialTambahan}
        className="flex flex-col items-center w-2/5 gap-y-4"
      >
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">ID Tutorial</label>
          <select name="id_tutorial" className="select w-full">
            {tutorials.map((t) => (
              <option key={t.id} value={t.id}>
                {t.id + ": " + t.name}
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
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Link</label>
          <input
            name="link"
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
