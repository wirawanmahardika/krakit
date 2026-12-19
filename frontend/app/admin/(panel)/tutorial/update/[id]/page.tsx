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
import type { TutorialType } from "@/types/tutorial";

export default function TutorialUpdatePage() {
  const { id } = useParams<{ id: string }>();
  const [tutorial, setTutorial] = useState<TutorialType>();

  useEffect(() => {
    if (!id) return;
    AxiosAdminAuth.get("/tutorial/" + id)
      .then((res) => setTutorial(res.data.data))
      .catch((err) => console.log(err));
  }, [id]);

  const updateTutorial = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const idToast = loadingToast();

    try {
      const res = await AxiosAdminAuth.patch(
        "/admin/tutorial/update/" + id,
        formData,
        { headers: { "Content-Type": "multipart/form-data" } }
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
      <h3 className="text-3xl font-bold">Update Tutorial</h3>
      <form
        onSubmit={updateTutorial}
        encType="multipart/form-data"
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
          <label className="font-medium text-lg">Thumbnail</label>
          <input
            name="thumbnail"
            type="file"
            className="file-input w-full"
            autoComplete="off"
          />
        </div>
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Video</label>
          <input
            name="video"
            type="file"
            className="file-input w-full"
            autoComplete="off"
          />
        </div>
        <div className="flex flex-col gap-y-1 w-full">
          <label className="font-medium text-lg">Description</label>
          <textarea
            defaultValue={tutorial?.description}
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
