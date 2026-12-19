"use client";

import axios from "axios";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useUserAuth } from "@/hooks/useAuth";
import { AxiosAuth } from "@/lib/axios";
import type { StepType } from "@/types/step";
import type { TutorialType } from "@/types/tutorial";

export default function LearnPage() {
  useUserAuth();

  const [steps, setSteps] = useState<StepType[]>([]);
  useEffect(() => {
    AxiosAuth.get("/steps")
      .then((res) => {
        setSteps(res.data.data || []);
      })
      .catch(() => {
        console.log("terjadi kesalahan");
      });
  }, []);

  return (
    <div className="container mx-auto p-5 min-h-screen">
      <h2 className="text-2xl md:text-3xl font-bold mt-10">
        Belajar materi terkait
      </h2>

      <div className="flex flex-col mt-7 shadow-xl">
        {steps.map((s) => (
          <Card key={s.id} id={s.id} title={s.name} />
        ))}
      </div>
    </div>
  );
}

function Card({ id, title }: { id: number; title: string }) {
  const [tutorials, setTutorials] = useState<TutorialType[]>([]);

  useEffect(() => {
    AxiosAuth.get("/tutorials?id_step=" + id)
      .then((res) => {
        setTutorials(res.data.data || []);
      })
      .catch((err: unknown) => {
        if (axios.isAxiosError(err) && err.response?.status === 404) {
          setTutorials([]);
        }
        console.log("Terjadi kesalahan");
      });
  }, [id]);

  return (
    <div className="collapse bg-base-100 border border-base-300">
      <input type="radio" name="my-accordion-1" />
      <div className="collapse-title font-semibold">{title}</div>
      <div className="collapse-content text-sm grid md:grid-cols-3 lg:grid-cols-4 gap-5">
        {tutorials.map((t) => (
          <div key={t.id} className="card bg-base-200 shadow-sm">
            <figure>
              <img className="w-full" src={t.thumbnail} alt={t.name} />
            </figure>
            <div className="card-body">
              <h2 className="card-title capitalize lg:text-xl">{t.name}</h2>
              <p className="lg:text-base">{t.description}</p>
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
        ))}
      </div>
    </div>
  );
}
