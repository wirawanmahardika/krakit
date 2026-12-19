import { Code2, Compass, PlayCircle } from "lucide-react";

const features = [
  {
    icon: Code2,
    badge: "Clean Architecture",
    title: "Ditulis oleh Programmer Berpengalaman",
    description:
      "Kode disusun rapi, modular, dan mudah dibaca menggunakan praktik terbaik industri modern sehingga kamu mudah mempelajarinya kembali.",
    accent: "text-primary bg-primary/15",
  },
  {
    icon: PlayCircle,
    badge: "Custom Walkthrough",
    title: "Video Belajar Khusus Project Request-mu",
    description:
      "Setiap milestone dilengkapi video penjelasan langsung dari kode project-mu sendiri—bukan materi generik—agar kamu siap presentasi dan demo.",
    accent: "text-accent bg-accent/15",
  },
  {
    icon: Compass,
    badge: "Curated Roadmap",
    title: "Rekomendasi Sumber Belajar Terkurasi",
    description:
      "Setiap video disertai tautan dokumentasi resmi, artikel terpilih, dan referensi lanjutan yang relevan dengan topik yang sedang dibahas.",
    accent: "text-secondary bg-secondary/15",
  },
];

export default function About() {
  return (
    <section id="why-us" className="py-20 lg:py-28">
      <div className="container mx-auto px-4 lg:px-8">
        <div className="grid lg:grid-cols-12 gap-8 items-end mb-14">
          <div className="lg:col-span-6 space-y-3">
            <span className="badge badge-outline badge-accent font-mono text-xs">
              KENAPA KRAKIT
            </span>
            <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
              Project-Based Learning dengan Harga Ramah Mahasiswa
            </h2>
          </div>
          <div className="lg:col-span-6">
            <p className="text-base-content/75 leading-relaxed">
              Krakit dirancang untuk membantumu menyelesaikan project tepat
              waktu sekaligus benar-benar memahami arsitektur, alur data, dan
              teknologi di baliknya. Hasil maksimal di kelas, skill nyata untuk
              karier selanjutnya.
            </p>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {features.map((feature) => {
            const Icon = feature.icon;
            return (
              <article
                key={feature.title}
                className="card bg-base-200 border border-base-300 hover:border-primary/50 transition-colors"
              >
                <div className="card-body gap-4">
                  <div className="flex items-center justify-between">
                    <div className={`p-3 rounded-xl ${feature.accent}`}>
                      <Icon className="size-6" />
                    </div>
                    <span className="badge badge-ghost badge-sm font-mono">
                      {feature.badge}
                    </span>
                  </div>
                  <h3 className="card-title text-lg leading-snug">
                    {feature.title}
                  </h3>
                  <p className="text-sm text-base-content/75 leading-relaxed">
                    {feature.description}
                  </p>
                </div>
              </article>
            );
          })}
        </div>
      </div>
    </section>
  );
}
