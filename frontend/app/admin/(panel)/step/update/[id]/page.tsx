"use client";

import axios from "axios";
import { useParams } from "next/navigation";
import { type FormEvent, useEffect, useState } from "react";
import { AxiosAdminAuth } from "@/lib/axios";
import {
  loadingErrorToast,
  loadingSuccessToast,
  loadingToast,
} from "@/lib/toast";
import type { StepType } from "@/types/step";

export default function StepUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const [step, setStep] = useState<StepType>();

  useEffect(() => {
    if (!id) return;
    AxiosAdminAuth.get("/step/" + id)
      .then((res) => {
        setStep(res.data.data);
      })
      .catch((err) => console.log(err));
  }, [id]);

  const updateStep = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const body = {
      name: String(formData.get("name") || ""),
      status: formData.get("status") === "true",
    };

    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.patch("/admin/step/update/" + id, body);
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
      <h3 className="text-3xl font-bold">Update Step</h3>
      <form
        onSubmit={updateStep}
        className="flex flex-col items-center w-2/5 gap-y-4"
      >
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Name</label>
          <input
            defaultValue={step?.name}
            name="name"
            type="text"
            className="input w-full"
          />
        </div>

        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Status</label>
          {step && (
            <select
              defaultValue={step.status ? "true" : "false"}
              name="status"
              className="select w-full"
            >
              <option value="false">Belum Selesai</option>
              <option value="true">Selesai</option>
            </select>
          )}
        </div>

        <button type="submit" className="btn btn-accent">
          Submit
        </button>
      </form>
    </div>
  );
}
