import type { StepType } from "./step";

export type TutorialType = {
  id: number;
  id_step: number;
  name: string;
  thumbnail: string;
  video: string;
  description: string;
  created_at: Date | string;
  updated_at: Date | string;
  step?: StepType;
};

export const defaultTutorial: TutorialType = {
  id: 0,
  id_step: 0,
  name: "",
  thumbnail: "",
  video: "",
  description: "",
  created_at: new Date(),
  updated_at: new Date(),
};
