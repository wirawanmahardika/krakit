export type UserType = {
  id: number;
  username: string;
  created_at: Date | string;
  updated_at: Date | string;
};

export const defaultUser: UserType = {
  id: 0,
  username: "",
  created_at: new Date(),
  updated_at: new Date(),
};
