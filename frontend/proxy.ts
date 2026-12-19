import { type NextRequest, NextResponse } from "next/server";
import { SESSION_ROLE_COOKIE } from "@/lib/auth";

const LEARNING_PREFIXES = ["/home", "/learn", "/watch"];

function matchesPrefix(pathname: string, prefixes: string[]): boolean {
  return prefixes.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`)
  );
}

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const role = request.cookies.get(SESSION_ROLE_COOKIE)?.value;

  if (pathname === "/login") {
    if (role) {
      return NextResponse.redirect(new URL("/home", request.url));
    }
    return NextResponse.next();
  }

  if (pathname === "/admin/login") {
    if (role === "admin") {
      return NextResponse.redirect(new URL("/admin", request.url));
    }
    return NextResponse.next();
  }

  if (pathname === "/admin" || pathname.startsWith("/admin/")) {
    if (role !== "admin") {
      return NextResponse.redirect(new URL("/admin/login", request.url));
    }
    return NextResponse.next();
  }

  if (matchesPrefix(pathname, LEARNING_PREFIXES)) {
    if (!role) {
      return NextResponse.redirect(new URL("/login", request.url));
    }
    return NextResponse.next();
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    "/home/:path*",
    "/learn/:path*",
    "/watch/:path*",
    "/admin/:path*",
    "/login",
  ],
};
