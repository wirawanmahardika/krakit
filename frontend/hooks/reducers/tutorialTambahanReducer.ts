import type { TutorialTambahanType } from "@/types/tutorialTambahan";

type ActionTutorialTambahanReducer = {
  type: "isi" | "hapus";
  payload: TutorialTambahanType[];
};

export function tutorialTambahanReducer(
  state: TutorialTambahanType[],
  action: ActionTutorialTambahanReducer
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
