"use client";

import { BookOpen, House, LogOut } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import type { MouseEvent, ReactNode } from "react";
import { logoutSession } from "@/lib/axios";

export default function LearningNavbar() {
  const router = useRouter();

  const openLogoutModal = () => {
    const modal = document.getElementById(
      "modal-box"
    ) as HTMLDialogElement | null;
    if (modal) {
      modal.showModal();
    }
  };

  const logout = async (e: MouseEvent<HTMLButtonElement>) => {
    e.stopPropagation();
    await logoutSession();
    router.push("/login");
  };

  return (
    <div className="dock dock-xl bg-neutral text-neutral-content">
      <Nav to="/home" icon={<House />} title="Home" />
      <Nav to="/learn" icon={<BookOpen />} title="Learn" />
      <div onClick={openLogoutModal} className="cursor-pointer">
        <LogOut />
        <span className="dock-label">Logout</span>

        <dialog id="modal-box" className="modal modal-bottom sm:modal-middle">
          <div className="modal-box">
            <h3 className="font-bold text-lg text-center">
              Yakin ingin logout?
            </h3>
            <div className="gap-x-5 mt-5 flex justify-center">
              <form method="dialog">
                <button className="btn btn-error">Tidak</button>
              </form>
              <button onClick={logout} className="btn btn-success">
                Ya
              </button>
            </div>
          </div>
        </dialog>
      </div>
    </div>
  );
}

function Nav({
  to,
  title,
  icon,
}: {
  to: string;
  title: string;
  icon: ReactNode;
}) {
  const pathname = usePathname();
  const isActive = pathname === to;

  return (
    <Link href={to} className={isActive ? "dock-active" : ""}>
      {icon}
      <span className="dock-label">{title}</span>
    </Link>
  );
}
