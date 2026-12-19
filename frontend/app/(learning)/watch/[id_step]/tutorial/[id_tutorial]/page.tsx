"use client";

import axios from "axios";
import dayjs from "dayjs";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { useUserAuth } from "@/hooks/useAuth";
import { AxiosAuth } from "@/lib/axios";
import type { TutorialType } from "@/types/tutorial";
import type { TutorialTambahanType } from "@/types/tutorialTambahan";

export default function WatchPage() {
  useUserAuth();
  const params = useParams<{ id_step: string; id_tutorial: string }>();
  const idStep = params.id_step;
  const idTutorial = params.id_tutorial;

  const [tutorial, setTutorial] = useState<TutorialType>();
  const [tutorials, setTutorials] = useState<TutorialType[]>([]);
  const [tutorialTambahans, setTutorialTambahans] = useState<
    TutorialTambahanType[]
  >([]);

  useEffect(() => {
    if (!idTutorial) return;
    AxiosAuth.get("/tutorial/" + idTutorial)
      .then((res) => {
        setTutorial(res.data.data);
      })
      .catch(() => {
        console.log("Terjadi kesalahan");
      });
  }, [idStep, idTutorial]);

  useEffect(() => {
    if (tutorial?.created_at && idStep) {
      AxiosAuth.get("/tutorials?id_step=" + idStep)
        .then((res) => {
          const list = (res.data.data || []) as TutorialType[];
          setTutorials(
            list.filter((t) => dayjs(t.created_at).isAfter(tutorial.created_at))
          );
        })
        .catch((err: unknown) => {
          if (axios.isAxiosError(err) && err.response?.status === 404) {
            setTutorials([]);
          }
          console.log("Terjadi kesalahan");
        });
    }
  }, [tutorial, idStep]);

  useEffect(() => {
    if (tutorial?.created_at && idTutorial) {
      AxiosAuth.get(`/tutorial/${idTutorial}/tutorial-tambahans`)
        .then((res) => {
          const list = res.data?.data as TutorialTambahanType[] | undefined;
          setTutorialTambahans(list || []);
        })
        .catch((err: unknown) => {
          if (axios.isAxiosError(err) && err.response?.status === 404) {
            setTutorialTambahans([]);
          }
          console.log("Terjadi kesalahan");
        });
    }
  }, [tutorial, idTutorial]);

  return (
    <div className="container mx-auto p-5 min-h-screen">
      <div className="grid md:grid-cols-3 gap-5">
        <div className="md:col-span-2 flex flex-col">
          <video
            key={tutorial?.video}
            className="w-full shadow-md border border-base-300"
            controls
          >
            {tutorial?.video && <source src={tutorial.video} type="video/mp4" />}
          </video>

          <div className="flex flex-col py-5">
            <h2 className="font-bold text-2xl">{tutorial?.name}</h2>
            <p className="mt-2">{tutorial?.description}</p>
            <span className="mt-5 text-lg font-semibold">
              Source Belajar Tambahan :{" "}
            </span>
            {tutorialTambahans.length > 0 ? (
              <ul className="text-sm list-disc list-inside">
                {tutorialTambahans.map((t) => (
                  <li key={t.id}>
                    <a
                      className="text-blue-600 hover:underline"
                      href={t.link}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      {t.name}
                    </a>
                  </li>
                ))}
              </ul>
            ) : (
              <div className="grid place-items-center h-32 md:h-full bg-base-200 rounded p-5 mt-3">
                <span className="font-medium text-lg m-auto italic">
                  Tidak ada sumber belajar tambahan
                </span>
              </div>
            )}
          </div>
        </div>

        <div className="flex flex-col gap-y-8">
          <span className="font-bold text-2xl">Next Materi</span>

          {tutorials.length ? (
            tutorials.map((t) => (
              <div key={t.id} className="card bg-base-200 shadow-sm">
                <figure>
                  <img className="w-full" src={t.thumbnail} alt={t.name} />
                </figure>
                <div className="card-body">
                  <h2 className="card-title">{t.name}</h2>
                  <p>{t.description}</p>
                  <div className="card-actions justify-end">
                    <Link
                      href={`/watch/${t.id_step}/tutorial/${t.id}`}
                      className="btn btn-primary"
                    >
                      Watch
                    </Link>
                  </div>
                </div>
              </div>
            ))
          ) : (
            <div className="grid place-items-center h-32 md:h-full bg-base-200 rounded p-5">
              <span className="font-medium text-lg m-auto italic">
                Tidak ada materi selanjutnya
              </span>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
