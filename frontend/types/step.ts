import type { UserType } from "./user";

export type StepType = {
  id: number;
  id_user: number;
  name: string;
  status: boolean;
  created_at: Date | string;
  updated_at: Date | string;
  user?: UserType;
};

export const defaultStep: StepType = {
  id: 0,
  id_user: 0,
  name: "",
  status: false,
  created_at: new Date(),
  updated_at: new Date(),
};
