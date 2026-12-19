import { type ReactNode, Suspense } from "react";
import LearningNavbar from "@/components/learning/Navbar";

export default function LearningLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-screen flex flex-col bg-base-100 pb-20 md:pb-8">
      <Suspense fallback={<div className="h-16 bg-base-200 border-b border-base-300" />}>
        <LearningNavbar />
      </Suspense>
      <main className="flex-1">{children}</main>
    </div>
  );
}
