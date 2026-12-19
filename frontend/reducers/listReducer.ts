export type ListAction<T extends { id: number }> =
  | { type: "set"; payload: T[] }
  | { type: "remove"; id: number }
  | { type: "update"; payload: T };

export function listReducer<T extends { id: number }>(
  state: T[],
  action: ListAction<T>
): T[] {
  switch (action.type) {
    case "set":
      return action.payload;
    case "remove":
      return state.filter((item) => item.id !== action.id);
    case "update":
      return state.map((item) =>
        item.id === action.payload.id ? action.payload : item
      );
    default:
      return state;
  }
}
