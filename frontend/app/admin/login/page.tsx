import type { Metadata } from "next";
import LoginForm from "@/components/auth/LoginForm";

export const metadata: Metadata = {
  title: "Admin Login",
  description: "Masuk ke panel administrator Krakit.",
};

export default function AdminLoginPage() {
  return <LoginForm mode="admin" />;
}
