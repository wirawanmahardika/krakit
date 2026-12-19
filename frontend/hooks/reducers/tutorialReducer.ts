import type { TutorialType } from "@/types/tutorial";

type ActionTutorialReducer = {
  type: "isi" | "hapus";
  payload: TutorialType[];
};

export function tutorialReducer(
  state: TutorialType[],
  action: ActionTutorialReducer
) {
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
