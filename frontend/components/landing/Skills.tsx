"use client";

import Image from "next/image";
import { useState } from "react";

type SkillCategory = "all" | "frontend" | "backend" | "database";

type SkillItem = {
  image: string;
  name: string;
  category: Exclude<SkillCategory, "all">;
  summary: string;
};

const skills: SkillItem[] = [
  {
    image: "/assets/skills/typescript.png",
    name: "TypeScript",
    category: "frontend",
    summary: "Static typing yang aman dan terstruktur untuk aplikasi web berskala besar.",
  },
  {
    image: "/assets/skills/javascript.png",
    name: "JavaScript",
    category: "frontend",
    summary: "Bahasa utama web interaktif modern di sisi klien maupun server.",
  },
  {
    image: "/assets/skills/react.png",
    name: "React",
    category: "frontend",
    summary: "UI berbasis komponen yang reaktif, modular, dan mudah dipelihara.",
  },
  {
    image: "/assets/skills/tailwindcss.png",
    name: "Tailwind CSS",
    category: "frontend",
    summary: "Styling utility-first untuk membangun desain presisi dan responsif.",
  },
  {
    image: "/assets/skills/bootstrap.png",
    name: "Bootstrap",
    category: "frontend",
    summary: "Framework CSS klasik dengan grid dan komponen siap pakai yang cepat.",
  },
  {
    image: "/assets/skills/go.png",
    name: "Go (Golang)",
    category: "backend",
    summary: "Bahasa backend performa tinggi, cepat, dan andal untuk layanan modern.",
  },
  {
    image: "/assets/skills/fiber.png",
    name: "Fiber",
    category: "backend",
    summary: "Web framework Go berbasis fasthttp untuk REST API yang ringan dan gesit.",
  },
  {
    image: "/assets/skills/laravel.png",
    name: "Laravel",
    category: "backend",
    summary: "Framework PHP ekspresif dengan Eloquent ORM dan ekosistem lengkap.",
  },
  {
    image: "/assets/skills/php.png",
    name: "PHP",
    category: "backend",
    summary: "Bahasa server-side populer untuk aplikasi web dinamis dan tugas kampus.",
  },
  {
    image: "/assets/skills/python.png",
    name: "Python",
    category: "backend",
    summary: "Sintaks bersih untuk web backend, automasi, hingga data science & AI.",
  },
  {
    image: "/assets/skills/mysql.png",
    name: "MySQL",
    category: "database",
    summary: "Database relasional cepat dan stabil untuk penyimpanan data terstruktur.",
  },
];

const categories: { value: SkillCategory; label: string }[] = [
  { value: "all", label: "Semua Stack" },
  { value: "frontend", label: "Frontend" },
  { value: "backend", label: "Backend" },
  { value: "database", label: "Database" },
];

export default function Skills() {
  const [activeCategory, setActiveCategory] = useState<SkillCategory>("all");

  const filtered =
    activeCategory === "all"
      ? skills
      : skills.filter((s) => s.category === activeCategory);

  return (
    <section
      id="expertise"
      className="py-20 lg:py-28 bg-base-200/60 border-y border-base-300/70"
    >
      <div className="container mx-auto px-4 lg:px-8">
        <div className="flex flex-col md:flex-row md:items-end justify-between gap-6 mb-12">
          <div className="space-y-3 max-w-xl">
            <span className="badge badge-outline badge-accent font-mono text-xs">
              TECH STACK
            </span>
            <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
              Teknologi Modern yang Kami Kuasai
            </h2>
            <p className="text-base-content/75 text-sm sm:text-base">
              Bebas pilih stack sesuai ketentuan mata kuliah atau kebutuhan
              project-mu.
            </p>
          </div>

          <div role="tablist" className="tabs tabs-box bg-base-100 p-1 w-fit">
            {categories.map((cat) => (
              <button
                key={cat.value}
                type="button"
                role="tab"
                onClick={() => setActiveCategory(cat.value)}
                className={`tab tab-sm font-medium ${
                  activeCategory === cat.value ? "tab-active" : ""
                }`}
              >
                {cat.label}
              </button>
            ))}
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
          {filtered.map((skill) => (
            <div
              key={skill.name}
              className="card bg-base-100 border border-base-300 hover:border-primary/50 transition-colors"
            >
              <div className="card-body p-5 gap-3">
                <div className="flex items-center gap-3.5">
                  <div className="size-12 rounded-xl bg-base-200 border border-base-300 flex items-center justify-center p-2 shrink-0">
                    <Image
                      src={skill.image}
                      alt={skill.name}
                      width={36}
                      height={36}
                      className="size-8 object-contain"
                    />
                  </div>
                  <div>
                    <h3 className="font-bold text-base">{skill.name}</h3>
                    <span className="badge badge-ghost badge-xs capitalize font-mono">
                      {skill.category}
                    </span>
                  </div>
                </div>
                <p className="text-xs sm:text-sm text-base-content/70 leading-relaxed">
                  {skill.summary}
                </p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
