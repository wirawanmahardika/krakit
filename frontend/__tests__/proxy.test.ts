import { describe, expect, it } from "bun:test";
import { NextRequest } from "next/server";
import { SESSION_ROLE_COOKIE } from "@/lib/auth";
import { proxy } from "@/proxy";

function createRequest(path: string, role?: string): NextRequest {
  const url = `http://localhost:4000${path}`;
  const headers = new Headers();
  if (role) {
    headers.set("cookie", `${SESSION_ROLE_COOKIE}=${role}`);
  }
  return new NextRequest(url, { headers });
}

describe("proxy route protection", () => {
  it("redirects unauthenticated users from learning routes to /login", () => {
    for (const path of ["/home", "/learn", "/watch/1/tutorial/2"]) {
      const res = proxy(createRequest(path));
      expect(res.status).toBe(307);
      expect(res.headers.get("location")).toBe("http://localhost:4000/login");
    }
  });

  it("allows authenticated users to access learning routes", () => {
    const res = proxy(createRequest("/home", "user"));
    expect(res.status).toBe(200);
  });

  it("redirects non-admin or unauthenticated users from /admin to /admin/login", () => {
    for (const role of [undefined, "user"]) {
      const res = proxy(createRequest("/admin/user", role));
      expect(res.status).toBe(307);
      expect(res.headers.get("location")).toBe(
        "http://localhost:4000/admin/login"
      );
    }
  });

  it("allows admin users to access /admin routes", () => {
    const res = proxy(createRequest("/admin/step", "admin"));
    expect(res.status).toBe(200);
  });

  it("redirects authenticated users away from /login", () => {
    const res = proxy(createRequest("/login", "user"));
    expect(res.status).toBe(307);
    expect(res.headers.get("location")).toBe("http://localhost:4000/home");
  });

  it("redirects authenticated admin away from /admin/login", () => {
    const res = proxy(createRequest("/admin/login", "admin"));
    expect(res.status).toBe(307);
    expect(res.headers.get("location")).toBe("http://localhost:4000/admin");
  });
});
