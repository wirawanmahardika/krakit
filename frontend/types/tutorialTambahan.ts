import type { TutorialType } from "./tutorial";

export type TutorialTambahanType = {
  id: number;
  id_tutorial: number;
  name: string;
  link: string;
  created_at: Date | string;
  updated_at: Date | string;
  tutorial?: TutorialType;
};

export const defaultTutorialTambahan: TutorialTambahanType = {
  id: 0,
  id_tutorial: 0,
  name: "",
  link: "",
  created_at: new Date(),
  updated_at: new Date(),
};
