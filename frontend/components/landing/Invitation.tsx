import { CreditCard, KeyRound, MessageSquareText } from "lucide-react";

const orderSteps = [
  {
    number: "01",
    icon: MessageSquareText,
    title: "Negosiasi & Rencana Project",
    description:
      "Ceritakan brief tugas, tech stack yang diinginkan, dan deadline lewat chat WhatsApp. Kita susun rencana milestone yang jelas bersama.",
  },
  {
    number: "02",
    icon: CreditCard,
    title: "Pembayaran Fleksibel",
    description:
      "Setelah scope dan biaya disepakati, lakukan pembayaran dengan mudah via transfer bank / mobile banking atau cash.",
  },
  {
    number: "03",
    icon: KeyRound,
    title: "Akses Akun & Ruang Belajar",
    description:
      "Kamu langsung mendapatkan akun Krakit untuk memantau progress pengerjaan secara live, menonton video tutorial khusus, dan membuka sumber belajar.",
  },
];

export default function Invitation() {
  return (
    <section id="how-to-order" className="py-20 lg:py-28">
      <div className="container mx-auto px-4 lg:px-8">
        <div className="text-center max-w-2xl mx-auto mb-14 space-y-3">
          <span className="badge badge-outline badge-secondary font-mono text-xs">
            ALUR KERJA
          </span>
          <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
            Mulai Project dalam 3 Langkah Mudah
          </h2>
          <p className="text-base-content/75">
            Proses cepat, jelas, dan transparan dari diskusi awal hingga project
            siap dipresentasikan.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {orderSteps.map((item) => {
            const Icon = item.icon;
            return (
              <div
                key={item.number}
                className="card bg-base-200 border border-base-300 relative overflow-hidden"
              >
                <div className="card-body gap-4">
                  <div className="flex items-center justify-between">
                    <div className="p-3 rounded-xl bg-primary/15 text-primary">
                      <Icon className="size-5" />
                    </div>
                    <span className="font-mono text-3xl font-extrabold text-base-content/15">
                      {item.number}
                    </span>
                  </div>
                  <h3 className="card-title text-lg">{item.title}</h3>
                  <p className="text-sm text-base-content/75 leading-relaxed">
                    {item.description}
                  </p>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}
