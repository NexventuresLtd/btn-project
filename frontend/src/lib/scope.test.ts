import { describe, expect, it } from "vitest";
import { pinnedPlantId, userRoles } from "./scope";

describe("site scope with several roles", () => {
  const plant = { id: "p1" };
  it("lists the main role first", () => {
    expect(userRoles({ role: "FINANCE_MANAGER", roles: ["FINANCE_MANAGER", "SALES_MANAGER"] })).toEqual(["FINANCE_MANAGER", "SALES_MANAGER"]);
    expect(userRoles({ role: "FINANCE_MANAGER" })).toEqual(["FINANCE_MANAGER"]);
    // a preview swaps the main role: stale roles are ignored
    expect(userRoles({ role: "OPERATOR", roles: ["FINANCE_MANAGER", "SALES_MANAGER"] })).toEqual(["OPERATOR"]);
  });
  it("pins only when every role is a site role", () => {
    expect(pinnedPlantId({ role: "SUPERVISOR", plant })).toBe("p1");
    expect(pinnedPlantId({ role: "SUPERVISOR", roles: ["SUPERVISOR", "STOCK_OFFICER"], plant })).toBe("p1");
    expect(pinnedPlantId({ role: "STOCK_OFFICER", roles: ["STOCK_OFFICER", "FINANCE_MANAGER"], plant })).toBeNull();
    expect(pinnedPlantId({ role: "FINANCE_MANAGER", roles: ["FINANCE_MANAGER", "SALES_MANAGER"], plant: null })).toBeNull();
  });
});
