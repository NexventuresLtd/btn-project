import { useMemo } from "react";
import { NavLink } from "react-router";
import { Menu } from "lucide-react";
import { NAV, type NavItem } from "@/app/nav";
import { useAuth } from "@/auth/AuthProvider";
import { cn } from "@/lib/cn";
import { useT } from "@/i18n";
import { userRoles } from "@/lib/scope";
import { useLayout } from "./LayoutContext";

/** Site roles work from a phone on the floor: they get an app-style bottom bar. Everyone else keeps the side menu. */
const SITE_ROLES = ["SUPERVISOR", "LEAD_OPERATOR", "OPERATOR", "STOCK_OFFICER"];
/** Preferred shortcuts, in order; the first four the user may open are shown. */
const PREFERRED = ["/", "/production", "/stock", "/materials", "/transfers", "/attendance", "/stock-counts"];
const MAX = 4;

export function useBottomNav(): boolean {
  const { user } = useAuth();
  return !!user && userRoles(user).every((r) => SITE_ROLES.includes(r));
}

export function BottomNav() {
  const { can } = useAuth();
  const { t } = useT();
  const { openMobileNav } = useLayout();
  const items = useMemo(() => {
    const all = NAV.flatMap((g) => g.items).filter((i) => (!i.money || can("money.view")) && (i.permission === "*" || (Array.isArray(i.permission) ? i.permission : [i.permission]).some(can)));
    return PREFERRED.map((to) => all.find((i) => i.to === to)).filter((i): i is NavItem => !!i).slice(0, MAX);
  }, [can]);
  const cell = "flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5 px-1 py-2 text-[11px] font-medium leading-tight transition-colors";
  return (
    <nav aria-label={t("layout.bottom.label")} className="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-white/95 pb-[env(safe-area-inset-bottom)] backdrop-blur-md lg:hidden">
      <ul className="mx-auto flex max-w-xl items-stretch">
        {items.map(({ to, labelKey, icon: Icon }) => (
          <li key={to} className="flex min-w-0 flex-1">
            <NavLink to={to} end={to === "/"} className={({ isActive }) => cn(cell, isActive ? "text-navy-800" : "text-slate-500 hover:text-slate-700")}>
              {({ isActive }) => (
                <>
                  <span className={cn("grid h-7 w-14 place-items-center rounded-full transition-colors", isActive && "bg-accent/20")}>
                    <Icon className={cn("size-[20px]", isActive && "text-navy-800")} />
                  </span>
                  <span className="max-w-full truncate">{t(labelKey)}</span>
                </>
              )}
            </NavLink>
          </li>
        ))}
        <li className="flex min-w-0 flex-1">
          <button type="button" onClick={openMobileNav} className={cn(cell, "text-slate-500 hover:text-slate-700")}>
            <span className="grid h-7 w-14 place-items-center"><Menu className="size-[20px]" /></span>
            <span className="max-w-full truncate">{t("layout.bottom.more")}</span>
          </button>
        </li>
      </ul>
    </nav>
  );
}
