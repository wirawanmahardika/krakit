import type { Metadata } from "next";
import LoginForm from "@/components/auth/LoginForm";

export const metadata: Metadata = {
  title: "Masuk",
  description: "Masuk ke dashboard belajar dan progress project Krakit.",
};

export default function UserLoginPage() {
  return <LoginForm mode="user" />;
}
