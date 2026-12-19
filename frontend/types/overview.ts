export type UserProfile = {
  id: number;
  username: string;
  role: string;
};

export type LearningStats = {
  total_steps: number;
  completed_steps: number;
  pending_steps: number;
  completion_rate: number;
  total_tutorials: number;
  total_resources: number;
};

export type LearningTutorialItem = {
  id: number;
  id_step: number;
  name: string;
  thumbnail: string;
  description: string;
  resources_count: number;
  created_at: string;
  updated_at: string;
};

export type LearningStepItem = {
  id: number;
  id_user: number;
  name: string;
  status: boolean;
  created_at: string;
  updated_at: string;
  tutorials: LearningTutorialItem[];
};

export type LearningOverview = {
  user: UserProfile;
  stats: LearningStats;
  steps: LearningStepItem[];
};

export type AdminStats = {
  total_users: number;
  total_steps: number;
  completed_steps: number;
  pending_steps: number;
  completion_rate: number;
  total_tutorials: number;
  total_resources: number;
};

export type AdminUserProgress = {
  id: number;
  username: string;
  total_steps: number;
  completed_steps: number;
  completion_rate: number;
  created_at: string;
};

export type AdminRecentStep = {
  id: number;
  name: string;
  status: boolean;
  username: string;
  created_at: string;
};

export type AdminRecentTutorial = {
  id: number;
  id_step: number;
  name: string;
  step_name: string;
  created_at: string;
};

export type AdminDashboard = {
  stats: AdminStats;
  user_progress: AdminUserProgress[];
  recent_steps: AdminRecentStep[];
  recent_tutorials: AdminRecentTutorial[];
};
