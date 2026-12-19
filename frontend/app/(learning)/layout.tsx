import { type ReactNode, Suspense } from "react";
import LearningNavbar from "@/components/learning/Navbar";

export default function LearningLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-screen flex flex-col bg-base-100 pb-20 md:pb-8">
      <Suspense fallback={<div className="h-16 bg-base-200 border-b border-base-300" />}>
        <LearningNavbar />
      </Suspense>
      <main className="flex-1">
        <Suspense
          fallback={
            <div className="container mx-auto px-4 lg:px-8 py-8 space-y-6">
              <div className="skeleton h-32 w-full rounded-box" />
              <div className="grid md:grid-cols-3 gap-6">
                <div className="skeleton h-64 rounded-box" />
                <div className="skeleton h-64 md:col-span-2 rounded-box" />
              </div>
            </div>
          }
        >
          {children}
        </Suspense>
      </main>
    </div>
  );
}
