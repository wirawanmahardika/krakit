export type ToastVariant = "loading" | "success" | "error" | "info";

export type ToastItem = {
  id: number;
  message: string;
  variant: ToastVariant;
};

type Listener = () => void;

let nextId = 1;
let toasts: ToastItem[] = [];
const listeners = new Set<Listener>();
const timers = new Map<number, ReturnType<typeof setTimeout>>();

function emit() {
  for (const listener of listeners) {
    listener();
  }
}

function scheduleDismiss(id: number, durationMs = 4500) {
  const existing = timers.get(id);
  if (existing) clearTimeout(existing);
  const timer = setTimeout(() => {
    dismissToast(id);
  }, durationMs);
  timers.set(id, timer);
}

export function subscribeToasts(listener: Listener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function getToastsSnapshot(): ToastItem[] {
  return toasts;
}

export function dismissToast(id: number): void {
  const existing = timers.get(id);
  if (existing) {
    clearTimeout(existing);
    timers.delete(id);
  }
  toasts = toasts.filter((t) => t.id !== id);
  emit();
}

export function loadingToast(text = "Sedang memproses..."): number {
  const id = nextId++;
  toasts = [...toasts, { id, message: text, variant: "loading" }];
  emit();
  return id;
}

export function loadingSuccessToast(id: number, text: string): void {
  toasts = toasts.map((t) =>
    t.id === id ? { ...t, message: text, variant: "success" } : t
  );
  emit();
  scheduleDismiss(id);
}

export function loadingErrorToast(id: number, text: string): void {
  toasts = toasts.map((t) =>
    t.id === id ? { ...t, message: text, variant: "error" } : t
  );
  emit();
  scheduleDismiss(id, 5500);
}

export function successToast(text: string): number {
  const id = nextId++;
  toasts = [...toasts, { id, message: text, variant: "success" }];
  emit();
  scheduleDismiss(id);
  return id;
}

export function errorToast(text: string): number {
  const id = nextId++;
  toasts = [...toasts, { id, message: text, variant: "error" }];
  emit();
  scheduleDismiss(id, 5500);
  return id;
}

export function infoToast(text: string): number {
  const id = nextId++;
  toasts = [...toasts, { id, message: text, variant: "info" }];
  emit();
  scheduleDismiss(id);
  return id;
}
