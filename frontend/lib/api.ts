import type { AdminDashboard, LearningOverview } from "@/types/overview";
import type { StepType } from "@/types/step";
import type { TutorialType } from "@/types/tutorial";
import type { TutorialTambahanType } from "@/types/tutorialTambahan";
import type { UserType } from "@/types/user";

const SERVER_URL = (process.env.NEXT_PUBLIC_SERVER_URL || "").replace(/\/+$/, "");

export class ApiError extends Error {
  readonly status: number;
  readonly data: unknown;

  constructor(status: number, message: string, data?: unknown) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.data = data;
  }
}

export function getErrorMessage(
  error: unknown,
  fallback = "Terjadi kesalahan, silakan coba lagi"
): string {
  if (error instanceof ApiError && error.message) {
    return error.message;
  }
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return fallback;
}

type AuthMode = "none" | "user" | "admin";

type ApiRequestOptions = Omit<RequestInit, "body"> & {
  auth?: AuthMode;
  body?: BodyInit | Record<string, unknown> | null;
};

type ApiEnvelope<T> = {
  message?: string;
  data: T;
};

export type LoginResponse = {
  message: string;
  token: string;
  token_type: string;
  expires_in: number;
  role: string;
};

let refreshPromise: Promise<string> | null = null;

function clearSessionAndRedirect(redirectPath: string) {
  if (typeof window !== "undefined") {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    window.location.href = redirectPath;
  }
}

async function parseResponseBody(response: Response): Promise<unknown> {
  const contentType = response.headers.get("content-type") || "";
  if (response.status === 204) return null;

  if (contentType.includes("application/json")) {
    try {
      return await response.json();
    } catch {
      return null;
    }
  }

  const text = await response.text();
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}

function extractMessage(payload: unknown, fallback: string): string {
  if (typeof payload === "string" && payload.trim().length > 0) {
    return payload.trim();
  }
  if (payload && typeof payload === "object") {
    const record = payload as Record<string, unknown>;
    if (typeof record.error === "string" && record.error.trim().length > 0) {
      return record.error.trim();
    }
    if (typeof record.message === "string" && record.message.trim().length > 0) {
      return record.message.trim();
    }
  }
  return fallback;
}

async function refreshAccessToken(): Promise<string> {
  if (!refreshPromise) {
    refreshPromise = fetch(`${SERVER_URL}/auth/refresh`, {
      method: "POST",
      credentials: "include",
    })
      .then(async (res) => {
        const data = (await parseResponseBody(res)) as Partial<LoginResponse> | null;
        if (!res.ok || !data?.token) {
          throw new ApiError(
            res.status,
            extractMessage(data, "Sesi telah berakhir, silakan login ulang"),
            data
          );
        }
        if (typeof window !== "undefined") {
          localStorage.setItem("token", String(data.token));
          if (data.role) {
            localStorage.setItem("role", String(data.role));
          }
        }
        return String(data.token);
      })
      .finally(() => {
        refreshPromise = null;
      });
  }
  return refreshPromise;
}

export async function apiFetch<T>(
  path: string,
  options: ApiRequestOptions = {},
  hasRetried = false
): Promise<T> {
  const { auth = "none", body, headers: inputHeaders, ...rest } = options;
  const headers = new Headers(inputHeaders);

  if (auth !== "none" && typeof window !== "undefined") {
    const token = localStorage.getItem("token");
    if (token) {
      headers.set("Authorization", `Bearer ${token}`);
    }
  }

  let preparedBody: BodyInit | undefined;
  if (body instanceof FormData || body instanceof Blob || typeof body === "string") {
    preparedBody = body;
  } else if (body && typeof body === "object") {
    if (!headers.has("Content-Type")) {
      headers.set("Content-Type", "application/json");
    }
    preparedBody = JSON.stringify(body);
  }

  const response = await fetch(`${SERVER_URL}${path}`, {
    ...rest,
    headers,
    body: preparedBody,
    credentials: "include",
  });

  const loginPath = auth === "admin" ? "/admin/login" : "/login";

  if (response.status === 403 && auth === "admin") {
    clearSessionAndRedirect(loginPath);
    throw new ApiError(403, "Akses ditolak");
  }

  if (response.status === 401 && auth !== "none" && !hasRetried) {
    try {
      const newToken = await refreshAccessToken();
      const retryHeaders = new Headers(inputHeaders);
      retryHeaders.set("Authorization", `Bearer ${newToken}`);
      return apiFetch<T>(
        path,
        {
          ...options,
          headers: retryHeaders,
        },
        true
      );
    } catch {
      clearSessionAndRedirect(loginPath);
      throw new ApiError(401, "Sesi berakhir, silakan login ulang");
    }
  }

  if (response.status === 401 && auth !== "none") {
    clearSessionAndRedirect(loginPath);
  }

  const payload = await parseResponseBody(response);

  if (!response.ok) {
    throw new ApiError(
      response.status,
      extractMessage(payload, `Permintaan gagal (${response.status})`),
      payload
    );
  }

  return payload as T;
}

export async function logoutSession(): Promise<void> {
  try {
    await fetch(`${SERVER_URL}/auth/logout`, {
      method: "POST",
      credentials: "include",
    });
  } catch {
    // Always clear local session even if backend is unreachable.
  } finally {
    if (typeof window !== "undefined") {
      localStorage.removeItem("token");
      localStorage.removeItem("role");
    }
  }
}

export const authApi = {
  login: (username: string, password: string) =>
    apiFetch<LoginResponse>("/login", {
      method: "POST",
      body: { username, password },
    }),
};

export const learningApi = {
  getOverview: (signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<LearningOverview>>("/learning/overview", {
      auth: "user",
      signal,
    }).then((res) => res.data),

  getStep: (idStep: string | number, signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<StepType>>(`/step/${idStep}`, {
      auth: "user",
      signal,
    }).then((res) => res.data),

  getTutorial: (idTutorial: string | number, signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<TutorialType>>(`/tutorial/${idTutorial}`, {
      auth: "user",
      signal,
    }).then((res) => res.data),

  getTutorialsByStep: async (
    idStep: string | number,
    signal?: AbortSignal
  ): Promise<TutorialType[]> => {
    try {
      const res = await apiFetch<ApiEnvelope<TutorialType[]>>(
        `/tutorials?id_step=${idStep}`,
        { auth: "user", signal }
      );
      return res.data || [];
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return [];
      throw err;
    }
  },

  getTutorialResources: async (
    idTutorial: string | number,
    signal?: AbortSignal
  ): Promise<TutorialTambahanType[]> => {
    try {
      const res = await apiFetch<ApiEnvelope<TutorialTambahanType[]>>(
        `/tutorial/${idTutorial}/tutorial-tambahans`,
        { auth: "user", signal }
      );
      return res.data || [];
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return [];
      throw err;
    }
  },
};

export const adminApi = {
  getDashboard: (signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<AdminDashboard>>("/admin/dashboard", {
      auth: "admin",
      signal,
    }).then((res) => res.data),

  // Users
  getUsers: async (signal?: AbortSignal): Promise<UserType[]> => {
    try {
      const res = await apiFetch<ApiEnvelope<UserType[]>>("/admin/users", {
        auth: "admin",
        signal,
      });
      return res.data || [];
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return [];
      throw err;
    }
  },
  getUser: (id: string | number, signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<UserType>>(`/admin/user/${id}`, {
      auth: "admin",
      signal,
    }).then((res) => res.data),
  createUser: (payload: { username: string; password: string }) =>
    apiFetch<string>("/admin/user", {
      method: "POST",
      auth: "admin",
      body: payload,
    }),
  updateUser: (
    id: string | number,
    payload: { username: string; password: string }
  ) =>
    apiFetch<string>(`/admin/user/update/${id}`, {
      method: "PATCH",
      auth: "admin",
      body: payload,
    }),
  deleteUser: (id: number) =>
    apiFetch<string>(`/admin/user/${id}`, {
      method: "DELETE",
      auth: "admin",
    }),

  // Steps
  getSteps: async (signal?: AbortSignal): Promise<StepType[]> => {
    try {
      const res = await apiFetch<ApiEnvelope<StepType[]>>("/admin/steps", {
        auth: "admin",
        signal,
      });
      return res.data || [];
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return [];
      throw err;
    }
  },
  getStep: (id: string | number, signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<StepType>>(`/step/${id}`, {
      auth: "admin",
      signal,
    }).then((res) => res.data),
  createStep: (payload: { id_user: number; name: string }) =>
    apiFetch<string>("/admin/step", {
      method: "POST",
      auth: "admin",
      body: payload,
    }),
  updateStep: (
    id: string | number,
    payload: { name?: string; status?: boolean }
  ) =>
    apiFetch<string>(`/admin/step/update/${id}`, {
      method: "PATCH",
      auth: "admin",
      body: payload,
    }),
  deleteStep: (id: number) =>
    apiFetch<string>(`/admin/step/${id}`, {
      method: "DELETE",
      auth: "admin",
    }),

  // Tutorials
  getTutorials: async (signal?: AbortSignal): Promise<TutorialType[]> => {
    try {
      const res = await apiFetch<ApiEnvelope<TutorialType[]>>("/admin/tutorials", {
        auth: "admin",
        signal,
      });
      return res.data || [];
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return [];
      throw err;
    }
  },
  getTutorial: (id: string | number, signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<TutorialType>>(`/tutorial/${id}`, {
      auth: "admin",
      signal,
    }).then((res) => res.data),
  createTutorial: (formData: FormData) =>
    apiFetch<string>("/admin/tutorial", {
      method: "POST",
      auth: "admin",
      body: formData,
    }),
  updateTutorial: (id: string | number, formData: FormData) =>
    apiFetch<string>(`/admin/tutorial/update/${id}`, {
      method: "PATCH",
      auth: "admin",
      body: formData,
    }),
  deleteTutorial: (id: number) =>
    apiFetch<string>(`/admin/tutorial/${id}`, {
      method: "DELETE",
      auth: "admin",
    }),

  // Tutorial Tambahan
  getResources: async (
    signal?: AbortSignal
  ): Promise<TutorialTambahanType[]> => {
    try {
      const res = await apiFetch<ApiEnvelope<TutorialTambahanType[]>>(
        "/admin/tutorial-tambahans",
        { auth: "admin", signal }
      );
      return res.data || [];
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return [];
      throw err;
    }
  },
  getResource: (id: string | number, signal?: AbortSignal) =>
    apiFetch<ApiEnvelope<TutorialTambahanType>>(
      `/admin/tutorial-tambahan/${id}`,
      { auth: "admin", signal }
    ).then((res) => res.data),
  createResource: (payload: {
    id_tutorial: number;
    name: string;
    link: string;
  }) =>
    apiFetch<string>("/admin/tutorial-tambahan", {
      method: "POST",
      auth: "admin",
      body: payload,
    }),
  updateResource: (
    id: string | number,
    payload: { name: string; link: string }
  ) =>
    apiFetch<string>(`/admin/tutorial-tambahan/update/${id}`, {
      method: "PATCH",
      auth: "admin",
      body: payload,
    }),
  deleteResource: (id: number) =>
    apiFetch<string>(`/admin/tutorial-tambahan/${id}`, {
      method: "DELETE",
      auth: "admin",
    }),
};
