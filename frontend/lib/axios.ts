import axios from "axios";

const SERVER_URL = process.env.NEXT_PUBLIC_SERVER_URL || "";

export const AxiosAuth = axios.create({
  withCredentials: true,
  baseURL: SERVER_URL,
});

AxiosAuth.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    config.headers.Authorization = "Bearer " + localStorage.getItem("token");
  }
  return config;
});

AxiosAuth.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 || err.status === 401) {
      if (typeof window !== "undefined") {
        localStorage.removeItem("token");
        window.location.href = "/login";
      }
    }
    return Promise.reject(err);
  }
);

export const AxiosAdminAuth = axios.create({
  withCredentials: true,
  baseURL: SERVER_URL,
});

AxiosAdminAuth.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    config.headers.Authorization = "Bearer " + localStorage.getItem("token");
  }
  return config;
});

AxiosAdminAuth.interceptors.response.use(
  (res) => res,
  (error) => {
    if (error.response?.status === 401 || error.status === 401) {
      if (typeof window !== "undefined") {
        localStorage.removeItem("token");
        localStorage.removeItem("role");
        window.location.href = "/admin/login";
      }
    }
    return Promise.reject(error);
  }
);
