import { describe, expect, it } from "vitest";
import { NAV, groupForPath } from "./nav";

describe("groupForPath", () => {
  it("finds the group of a page, preferring the longest match", () => {
    expect(groupForPath(NAV, "/")).toBe("overview");
    expect(groupForPath(NAV, "/production")).toBe("operations");
    expect(groupForPath(NAV, "/products/abc")).toBe("operations");
    expect(groupForPath(NAV, "/materials/list")).toBe("operations");
    expect(groupForPath(NAV, "/sales/customers/42")).toBe("commercial");
    expect(groupForPath(NAV, "/payroll/workers")).toBe("people");
    expect(groupForPath(NAV, "/finance/cash-flow")).toBe("finance");
    expect(groupForPath(NAV, "/admin/settings")).toBe("administration");
  });
  it("returns null for pages outside the menu", () => {
    expect(groupForPath(NAV, "/account/security")).toBeNull();
    expect(groupForPath(NAV, "/productsx")).toBeNull();
  });
});
