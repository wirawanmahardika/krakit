import { type ReactNode, Suspense } from "react";
import LearningNavbar from "@/components/learning/Navbar";

export default function LearningLayout({ children }: { children: ReactNode }) {
  return (
    <div className="relative pb-20">
      <Suspense fallback={null}>{children}</Suspense>
      <Suspense fallback={null}>
        <LearningNavbar />
      </Suspense>
    </div>
  );
}
