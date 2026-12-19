import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import type { ReactNode } from "react";

type AdminFormShellProps = {
  title: string;
  description: string;
  backHref: string;
  backLabel: string;
  children: ReactNode;
};

export default function AdminFormShell({
  title,
  description,
  backHref,
  backLabel,
  children,
}: AdminFormShellProps) {
  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="flex items-center justify-between gap-4">
        <Link href={backHref} className="btn btn-ghost btn-sm gap-1.5 px-2">
          <ArrowLeft className="size-4" />
          {backLabel}
        </Link>
      </div>

      <div className="card bg-base-200 border border-base-300 shadow-sm">
        <div className="card-body p-6 sm:p-8 gap-6">
          <div className="space-y-1 border-b border-base-300 pb-4">
            <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
            <p className="text-sm text-base-content/70">{description}</p>
          </div>
          {children}
        </div>
      </div>
    </div>
  );
}
