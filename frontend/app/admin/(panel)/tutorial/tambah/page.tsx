"use client";

import axios from "axios";
import { type FormEvent, useEffect, useState } from "react";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import type { StepType } from "@/types/step";

export default function TutorialTambahPage() {
  const [steps, setSteps] = useState<StepType[]>([]);

  useEffect(() => {
    AxiosAdminAuth.get("/admin/steps")
      .then((res) => {
        setSteps(res.data.data || []);
      })
      .catch((err) => {
        console.log(err);
      });
  }, []);

  const tambahTutorial = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const idToast = loadingToast();

    try {
      const res = await AxiosAdminAuth.post("/admin/tutorial", formData, {
        headers: { "Content-Type": "multipart/form-data" },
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
    <div className="flex flex-col items-center justify-center h-full gap-y-9">
      <h3 className="text-3xl font-bold">Tambah Tutorial</h3>
      <form
        onSubmit={tambahTutorial}
        encType="multipart/form-data"
        className="flex flex-col items-center w-2/5 gap-y-4"
      >
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">ID Step</label>
          <select name="id_step" className="select w-full" required>
            {steps.map((s) => (
              <option key={s.id} value={s.id}>
                {s.id + ": " + s.name}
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
          <label className="font-medium text-lg">Thumbnail</label>
          <input
            name="thumbnail"
            type="file"
            className="file-input w-full"
            autoComplete="off"
            required
          />
        </div>
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Video</label>
          <input
            name="video"
            type="file"
            className="file-input w-full"
            autoComplete="off"
            required
          />
        </div>
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Description</label>
          <textarea
            name="description"
            rows={5}
            className="textarea w-full"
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
