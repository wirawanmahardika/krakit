import { describe, expect, it } from "bun:test";
import { listReducer } from "@/reducers/listReducer";

type Item = { id: number; name: string; active: boolean };

const sampleItems: Item[] = [
  { id: 1, name: "Setup Repo", active: false },
  { id: 2, name: "Auth Module", active: true },
];

describe("listReducer", () => {
  it("replaces state on set action", () => {
    const next = listReducer<Item>([], { type: "set", payload: sampleItems });
    expect(next).toEqual(sampleItems);
  });

  it("removes matching item by id", () => {
    const next = listReducer<Item>(sampleItems, { type: "remove", id: 1 });
    expect(next).toEqual([{ id: 2, name: "Auth Module", active: true }]);
  });

  it("updates matching item immutably", () => {
    const updated: Item = { id: 1, name: "Setup Repo", active: true };
    const next = listReducer<Item>(sampleItems, {
      type: "update",
      payload: updated,
    });
    expect(next[0]).toEqual(updated);
    expect(next[1]).toEqual(sampleItems[1]);
    expect(sampleItems[0].active).toBe(false);
  });
});
