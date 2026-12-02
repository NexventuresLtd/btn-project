import { Suspense, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, NavLink, Outlet, useLocation, useNavigate } from "react-router";
import { ChevronDown, CircleHelp, Compass, Eye, EyeOff, FileText, KeyRound, LifeBuoy, Lock, LogOut, Menu, ShieldCheck, X } from "lucide-react";
import { ViewAsBar, ViewAsDialog, ViewAsSelect } from "@/components/ViewAs";
import { NAV, groupForPath, type NavGroup } from "@/app/nav";
import { prefetchRoute } from "@/app/prefetch";
import { useAuth } from "@/auth/AuthProvider";
import { cn } from "@/lib/cn";
import { formatDate, todayISO } from "@/lib/dates";
import { useBranding } from "@/branding";
import { useT } from "@/i18n";
import { userRoles } from "@/lib/scope";
import { PageLoader } from "@/components/ui";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { ConnectionIndicator } from "@/offline/ui/ConnectionIndicator";
import { SyncNavBadge } from "@/offline/ui/SyncNavBadge";
import { OfflineDataBanner } from "@/offline/ui/OfflineDataBanner";
import { OnlineOnlyZone, isOnlineOnlyPath } from "@/offline/onlineOnly";
import { GuideProvider, useGuide, NAV_REVEAL_EVENT, USER_MENU_EVENT } from "@/components/guide";
import { NotificationBell } from "@/modules/notifications/NotificationBell";
import { BellRing } from "lucide-react";
import { MonitorSmartphone } from "lucide-react"; // F3: my devices
import { FunctionSearch } from "@/components/FunctionSearch";
import { LayoutContext } from "./LayoutContext";
import { BottomNav, useBottomNav } from "./BottomNav";
import { useInstallPrompt } from "@/lib/useInstallPrompt";
import { Download } from "lucide-react";

function initials(name: string) {
  return name.split(/\s+/).filter(Boolean).slice(0, 2).map((p) => p[0]!.toUpperCase()).join("");
}

/** Users who can see this many menu groups get a "Workspace" picker instead of one long sidebar. */
const WORKSPACE_MIN_GROUPS = 4;
const ALL = "all";

function readWorkspace(key: string): string {
  try {
    return localStorage.getItem(key) ?? "overview";
  } catch {
    return "overview";
  }
}

/**
 * Workspace = one menu group at a time (plus the dashboard), for people who can see most of the app (administrators,
 * directors). Remembered per user and per previewed role; follows the page you open (links, search, the guided tour).
 */
function useWorkspace(groups: NavGroup[]) {
  const { user } = useAuth();
  const location = useLocation();
  const enabled = groups.length >= WORKSPACE_MIN_GROUPS;
  const key = `btn.workspace.${user?.id ?? "anon"}.${user?.role ?? ""}`;
  const [ws, setWs] = useState(() => readWorkspace(key));
  useEffect(() => setWs(readWorkspace(key)), [key]);
  const choose = useCallback((id: string) => {
    setWs(id);
    try {
      localStorage.setItem(key, id);
    } catch { /* private mode: not remembered */ }
  }, [key]);
  // opening a page from another workspace (link, back button, typed URL) switches to it
  useEffect(() => {
    if (!enabled) return;
    const g = groupForPath(groups, location.pathname);
    if (g && ws !== ALL && g !== ws && location.pathname !== "/") choose(g); // the dashboard is in every workspace
  }, [enabled, groups, location.pathname, ws, choose]);
  // the guided tour pointing at a menu item in another workspace
  useEffect(() => {
    if (!enabled) return;
    const reveal = (e: Event) => {
      const g = groupForPath(groups, (e as CustomEvent<string>).detail);
      if (g && ws !== ALL && g !== ws) choose(g);
    };
    window.addEventListener(NAV_REVEAL_EVENT, reveal);
    return () => window.removeEventListener(NAV_REVEAL_EVENT, reveal);
  }, [enabled, groups, ws, choose]);
  const current = enabled && groups.some((g) => g.id === ws) ? ws : ALL;
  return { enabled, current, choose };
}

function Sidebar({ onNavigate }: { onNavigate?: () => void }) {
  const { can } = useAuth();
  const { t } = useT();
  const b = useBranding();
  const navigate = useNavigate();
  const visible = useMemo(() => NAV.map((g) => ({
    ...g,
    items: g.items.filter((i) => (!i.money || can("money.view")) && (i.permission === "*" || (Array.isArray(i.permission) ? i.permission : [i.permission]).some(can))),
  })).filter((g) => g.items.length > 0), [can]);
  const { enabled, current, choose } = useWorkspace(visible);
  // in a workspace: the dashboard stays on top, then that group only
  const shown = current === ALL ? visible : visible.flatMap((g) => {
    if (g.id === current) return [g];
    if (g.id === "overview") {
      const dash = g.items.filter((i) => i.to === "/");
      return dash.length ? [{ ...g, items: dash }] : [];
    }
    return [];
  });
  const pick = (id: string) => {
    choose(id);
    const first = visible.find((g) => g.id === id)?.items[0];
    if (id !== ALL && first) {
      navigate(first.to);
      onNavigate?.();
    }
  };
  return (
    <div data-tour="sidebar" className="flex h-full flex-col bg-navy-800 text-navy-100">
      <Link to="/" onClick={onNavigate} className="flex h-[72px] shrink-0 items-center px-6">
        <img src={b.logoDarkUrl} alt={b.name} className="h-9 w-auto max-w-full object-contain" />
      </Link>
      {enabled ? (
        <div className="px-3 pb-3">
          <label htmlFor="workspace" className="mb-1 block px-1 text-[10.5px] font-semibold tracking-[0.12em] text-navy-200 uppercase">{t("layout.workspace.label")}</label>
          <select
            id="workspace"
            data-tour="workspace"
            value={current}
            onChange={(e) => pick(e.target.value)}
            className="w-full rounded-xl border border-white/10 bg-white/10 px-3 py-2 text-[13.5px] font-medium text-white outline-none focus:ring-2 focus:ring-accent [&>option]:text-slate-900"
          >
            {visible.map((g) => <option key={g.id} value={g.id}>{t(g.labelKey)}</option>)}
            <option value={ALL}>{t("layout.workspace.all")}</option>
          </select>
        </div>
      ) : null}
      <ViewAsSelect onSwitched={onNavigate} />
      <nav aria-label={t("layout.mainNav")} className="flex-1 space-y-6 overflow-y-auto px-3 pt-2 pb-6">
        {shown.map((group) => {
          const items = group.items;
          return (
            <div key={group.id} data-tour={`nav-group-${group.id}`}>
              <p className="mb-1.5 px-3 text-[10.5px] font-semibold tracking-[0.12em] text-navy-200 uppercase">{t(group.labelKey)}</p>
              <ul className="space-y-0.5">
                {items.map(({ to, labelKey, icon: Icon }) => (
                  <li key={to}>
                    <NavLink
                      to={to}
                      data-tour-nav={to}
                      end={to === "/" || to === "/sales" || to === "/payroll" || to === "/finance"}
                      onClick={onNavigate}
                      onMouseEnter={() => prefetchRoute(to)}
                      onFocus={() => prefetchRoute(to)}
                      className={({ isActive }) =>
                        cn(
                          "group relative flex items-center gap-3 rounded-xl px-3 py-2.5 text-[13.5px] leading-snug font-medium transition-colors",
                          isActive ? "bg-white/10 text-white" : "text-navy-200/85 hover:bg-white/5 hover:text-white",
                        )
                      }
                    >
                      {({ isActive }) => (
                        <>
                          {isActive ? <span className="absolute top-2 bottom-2 left-0 w-[3px] rounded-r-full bg-accent" /> : null}
                          <Icon className={cn("size-[18px] shrink-0", isActive ? "text-accent" : "text-navy-300 group-hover:text-navy-100")} />
                          <span className="min-w-0">{t(labelKey)}</span>
                          {to === "/sync-issues" ? <SyncNavBadge /> : null}
                        </>
                      )}
                    </NavLink>
                  </li>
                ))}
              </ul>
            </div>
          );
        })}
      </nav>
      <div className="mx-3 mb-4 rounded-xl bg-white/5 p-3.5 ring-1 ring-white/10">
        <p className="text-[11px] font-semibold text-navy-200">{t("common.appName")}</p>
        <p className="mt-0.5 text-[11px] text-navy-200">{t("layout.sidebar.kigali", { date: formatDate(todayISO()) })}</p>
      </div>
    </div>
  );
}

function UserMenu() {
  const { user, logout, exitViewAs } = useAuth();
  const { t, tx } = useT();
  const [viewAsOpen, setViewAsOpen] = useState(false);
  const { startTour } = useGuide();
  const install = useInstallPrompt();
  const [iosHint, setIosHint] = useState(false);
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const close = (e: MouseEvent) => ref.current && !ref.current.contains(e.target as Node) && setOpen(false);
    const onTour = (e: Event) => setOpen(!!(e as CustomEvent<boolean>).detail);
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", close);
    document.addEventListener("keydown", esc);
    window.addEventListener(USER_MENU_EVENT, onTour);
    return () => {
      document.removeEventListener("mousedown", close);
      document.removeEventListener("keydown", esc);
      window.removeEventListener(USER_MENU_EVENT, onTour);
    };
  }, []);
  if (!user) return null;
  const go = (to: string) => { setOpen(false); navigate(to); };
  const roleLabels = userRoles(user).map((r) => tx(`enums.role.${r}`, undefined, r === user.role ? user.roleLabel : r));
  const item = "flex w-full items-center gap-2.5 px-4 py-2.5 text-left text-sm text-slate-700 hover:bg-slate-50";
  return (
    <div className="relative" ref={ref} data-tour="user-menu">
      <button onClick={() => setOpen((o) => !o)} aria-haspopup="menu" aria-expanded={open} aria-label={t("layout.menu.account")} className="flex items-center gap-3 rounded-xl py-1.5 pr-2 pl-1.5 transition hover:bg-slate-100">
        <span className="grid size-9 place-items-center rounded-xl bg-navy-800 text-[13px] font-bold text-white">{initials(user.name)}</span>
        <span className="hidden max-w-[14rem] text-left sm:block">
          <span className="block truncate text-[13px] leading-tight font-semibold text-slate-800">{user.name}</span>
          <span className="block truncate text-[11.5px] leading-tight text-slate-500" title={roleLabels.length > 1 ? t("layout.user.allRoles", { roles: roleLabels.join(", ") }) : undefined}>
            {roleLabels[0]}{roleLabels.length > 1 ? ` ${t("layout.user.moreRoles", { count: roleLabels.length - 1 })}` : ""}{user.plant ? ` · ${user.plant.code}` : ""}
          </span>
        </span>
        <ChevronDown className="size-4 text-slate-400" />
      </button>
      {open ? (
        <div role="menu" className="absolute right-0 z-30 mt-2 w-72 max-w-[calc(100vw-1rem)] overflow-hidden rounded-2xl border border-line bg-white shadow-xl">
          <div className="border-b border-line px-4 py-3">
            <p className="truncate text-sm font-semibold text-slate-800">{user.name}</p>
            <p className="truncate text-xs text-slate-500">{user.email}</p>
            {roleLabels.length > 1 ? <p className="mt-1 text-xs leading-snug text-slate-600">{t("layout.user.allRoles", { roles: roleLabels.join(", ") })}</p> : null}
          </div>
          <button role="menuitem" data-tour="menu-security" onClick={() => go("/account/security")} className={item}><ShieldCheck className="size-4 shrink-0 text-slate-400" /> {t("layout.menu.security")}</button>
          <button role="menuitem" onClick={() => go("/account/devices")} className={item}><MonitorSmartphone className="size-4 shrink-0 text-slate-400" /> {t("session.menu.devices")}</button>
          <button role="menuitem" onClick={() => go("/notifications/preferences")} className={item}><BellRing className="size-4 shrink-0 text-slate-400" /> {t("notifications.settings")}</button>
          <button role="menuitem" onClick={() => go("/account/password")} className={item}><KeyRound className="size-4 shrink-0 text-slate-400" /> {t("layout.menu.changePassword")}</button>
          <button role="menuitem" onClick={() => { setOpen(false); startTour(); }} className={item}><Compass className="size-4 shrink-0 text-slate-400" /> {t("layout.menu.takeTour")}</button>
          {install.canPrompt || install.ios ? (
            <>
              <button role="menuitem" onClick={() => { if (install.canPrompt) { setOpen(false); void install.install(); } else setIosHint((v) => !v); }} className={item}><Download className="size-4 shrink-0 text-slate-400" /> {t("layout.menu.install")}</button>
              {iosHint && !install.canPrompt ? <p className="px-4 pb-2 text-xs leading-snug text-slate-500">{t("layout.install.iosHint")}</p> : null}
            </>
          ) : null}
          <button role="menuitem" onClick={() => go("/help")} className={item}><LifeBuoy className="size-4 shrink-0 text-slate-400" /> {t("layout.menu.help")}</button>
          <button role="menuitem" onClick={() => go("/terms")} className={item}><FileText className="size-4 shrink-0 text-slate-400" /> {t("legal.terms.title")}</button>
          <button role="menuitem" onClick={() => go("/privacy")} className={item}><Lock className="size-4 shrink-0 text-slate-400" /> {t("legal.privacy.title")}</button>
          {user.viewAs ? (
            <button role="menuitem" onClick={() => { setOpen(false); void exitViewAs().then(() => navigate("/")); }} className={item}><EyeOff className="size-4 shrink-0 text-slate-400" /> {t("layout.viewAs.exit")}</button>
          ) : user.role === "SUPER_ADMIN" ? (
            <button role="menuitem" onClick={() => { setOpen(false); setViewAsOpen(true); }} className={item}><Eye className="size-4 shrink-0 text-slate-400" /> {t("layout.viewAs.menu")}</button>
          ) : null}
          <button role="menuitem" onClick={() => void logout().then((ok) => ok && navigate("/login"))} className="flex w-full items-center gap-2.5 border-t border-line px-4 py-2.5 text-left text-sm text-red-600 hover:bg-red-50"><LogOut className="size-4 shrink-0" /> {t("layout.menu.signOut")}</button>
        </div>
      ) : null}
      <ViewAsDialog open={viewAsOpen} onClose={() => setViewAsOpen(false)} />
    </div>
  );
}

function GuideButton() {
  const { t } = useT();
  const { startTour } = useGuide();
  return (
    <button onClick={startTour} data-tour="guide-button" aria-label={t("layout.guide")} title={t("layout.guide")} className="grid size-9 place-items-center rounded-xl text-slate-600 transition hover:bg-slate-100">
      <CircleHelp className="size-[18px]" />
    </button>
  );
}

export function AppLayout() {
  const [mobileOpen, setMobileOpen] = useState(false);
  const location = useLocation();
  const { t } = useT();
  useEffect(() => setMobileOpen(false), [location.pathname]);
  const ctx = useMemo(() => ({
    openMobileNav: () => setMobileOpen(true),
    closeMobileNav: () => setMobileOpen(false),
    isMobile: () => window.matchMedia("(max-width: 1023px)").matches,
  }), []);
  const closeNav = useCallback(() => setMobileOpen(false), []);
  const bottomNav = useBottomNav();

  return (
    <LayoutContext.Provider value={ctx}>
      <GuideProvider>
        <div className="min-h-svh">
          <a href="#main" className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[80] focus:rounded-lg focus:bg-white focus:px-3 focus:py-2 focus:text-sm focus:shadow-lg">{t("layout.skipToContent")}</a>
          <aside className="fixed inset-y-0 left-0 z-20 hidden w-64 lg:block"><Sidebar /></aside>
          {mobileOpen ? (
            <div className="fixed inset-0 z-40 lg:hidden">
              <div className="absolute inset-0 bg-navy-950/50" onClick={closeNav} />
              <aside className="absolute inset-y-0 left-0 w-72 shadow-2xl"><Sidebar onNavigate={closeNav} /></aside>
              <button onClick={closeNav} className="absolute top-4 left-[300px] rounded-lg bg-white/10 p-2 text-white" aria-label={t("common.closeMenu")}><X className="size-5" /></button>
            </div>
          ) : null}
          <div className="lg:pl-64">
            <ViewAsBar />
            <header className="sticky top-0 z-10 flex h-[72px] items-center justify-between gap-2 border-b border-line bg-white/85 px-3 backdrop-blur-md sm:gap-4 sm:px-8">
              <button onClick={() => setMobileOpen(true)} className="rounded-lg p-2 text-slate-600 hover:bg-slate-100 lg:hidden" aria-label={t("common.openMenu")}><Menu className="size-5" /></button>
              <div className="hidden min-w-0 max-w-xl flex-1 lg:block" data-tour="function-search"><FunctionSearch /></div>
              <div className="flex items-center gap-1 sm:gap-2">
                <ConnectionIndicator />
                <NotificationBell />
                <LanguageSwitcher />
                <GuideButton />
                <UserMenu />
              </div>
            </header>
            <div className="border-b border-line bg-white px-3 py-2 sm:px-8 lg:hidden"><FunctionSearch /></div>
            <main id="main" className={cn("w-full px-4 py-7 sm:px-8", bottomNav && "pb-28 lg:pb-7")}>
              <OfflineDataBanner />
              <OnlineOnlyZone enabled={isOnlineOnlyPath(location.pathname)}>
                <Suspense fallback={<PageLoader />}>
                  <Outlet />
                </Suspense>
              </OnlineOnlyZone>
            </main>
          </div>
        </div>
        {bottomNav ? <BottomNav /> : null}
      </GuideProvider>
    </LayoutContext.Provider>
  );
}
