import type { UserType } from "@/types/user";

type ActionUserReducer = {
  type: "isi" | "hapus";
  payload: UserType[];
};

export function userReducer(state: UserType[], action: ActionUserReducer) {
  switch (action.type) {
    case "isi":
      return action.payload;
    case "hapus": {
      const id = action.payload[0].id;
      return state.filter((s) => s.id !== id);
    }
    default:
      return state;
  }
}
