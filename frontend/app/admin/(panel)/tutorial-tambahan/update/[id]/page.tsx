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
import type { TutorialTambahanType } from "@/types/tutorialTambahan";

export default function TutorialTambahanUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const [tutorial, setTutorial] = useState<TutorialTambahanType>();

  useEffect(() => {
    if (!id) return;
    AxiosAdminAuth.get("/admin/tutorial-tambahan/" + id)
      .then((res) => {
        setTutorial(res.data.data);
      })
      .catch((err) => {
        console.log(err);
      });
  }, [id]);

  const updateTutorialTambahan = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const body = {
      name: String(formData.get("name") || ""),
      link: String(formData.get("link") || ""),
    };

    const idToast = loadingToast();
    try {
      const res = await AxiosAdminAuth.patch(
        "/admin/tutorial-tambahan/update/" + id,
        body
      );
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
      <h3 className="text-3xl font-bold">Update Tutorial Tambahan</h3>
      <form
        onSubmit={updateTutorialTambahan}
        className="flex flex-col items-center w-2/5 gap-y-4"
      >
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Name</label>
          <input
            defaultValue={tutorial?.name}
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
            defaultValue={tutorial?.link}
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
