import axios, { type AxiosInstance, type InternalAxiosRequestConfig } from "axios";

const SERVER_URL = process.env.NEXT_PUBLIC_SERVER_URL || "";

type RetryableRequestConfig = InternalAxiosRequestConfig & {
  _retry?: boolean;
};

let refreshPromise: Promise<string> | null = null;

async function refreshAccessToken(): Promise<string> {
  if (!refreshPromise) {
    refreshPromise = axios
      .post(
        `${SERVER_URL}/auth/refresh`,
        {},
        { withCredentials: true }
      )
      .then((res) => {
        const newToken = String(res.data?.token || "");
        if (!newToken) {
          throw new Error("Empty access token from refresh");
        }
        if (typeof window !== "undefined") {
          localStorage.setItem("token", newToken);
          if (res.data?.role) {
            localStorage.setItem("role", String(res.data.role));
          }
        }
        return newToken;
      })
      .finally(() => {
        refreshPromise = null;
      });
  }
  return refreshPromise;
}

export async function logoutSession(): Promise<void> {
  try {
    await axios.post(`${SERVER_URL}/auth/logout`, {}, { withCredentials: true });
  } catch {
    // Always clear local session even if the server is unreachable.
  } finally {
    if (typeof window !== "undefined") {
      localStorage.removeItem("token");
      localStorage.removeItem("role");
    }
  }
}

function clearAndRedirect(redirectPath: string) {
  if (typeof window !== "undefined") {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    window.location.href = redirectPath;
  }
}

function attachInterceptors(
  instance: AxiosInstance,
  loginPath: string,
  redirectOnForbidden = false
) {
  instance.interceptors.request.use((config) => {
    if (typeof window !== "undefined") {
      const token = localStorage.getItem("token");
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
    }
    return config;
  });

  instance.interceptors.response.use(
    (res) => res,
    async (error) => {
      const status = error.response?.status ?? error.status;
      const originalRequest = error.config as RetryableRequestConfig | undefined;

      if (status === 403 && redirectOnForbidden) {
        clearAndRedirect(loginPath);
        return Promise.reject(error);
      }

      if (status === 401 && originalRequest && !originalRequest._retry) {
        originalRequest._retry = true;
        try {
          const newToken = await refreshAccessToken();
          originalRequest.headers.Authorization = `Bearer ${newToken}`;
          return instance(originalRequest);
        } catch {
          clearAndRedirect(loginPath);
          return Promise.reject(error);
        }
      }

      if (status === 401) {
        clearAndRedirect(loginPath);
      }

      return Promise.reject(error);
    }
  );
}

export const AxiosAuth = axios.create({
  withCredentials: true,
  baseURL: SERVER_URL,
});
attachInterceptors(AxiosAuth, "/login");

export const AxiosAdminAuth = axios.create({
  withCredentials: true,
  baseURL: SERVER_URL,
});
attachInterceptors(AxiosAdminAuth, "/admin/login", true);
