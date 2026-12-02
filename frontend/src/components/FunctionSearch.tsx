import { useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { ArrowRight, Search, Zap } from "lucide-react";
import { NAV } from "@/app/nav";
import { useAuth } from "@/auth/AuthProvider";
import { cn } from "@/lib/cn";
import { useT, type TKey } from "@/i18n";
import type { LucideIcon } from "lucide-react";
import { ArrowDownToLine, Boxes, CalendarClock, CircleCheck, ClipboardCheck, DatabaseBackup, FileText, HandCoins, Package, PackageMinus, PiggyBank, Receipt, ShoppingBag, SlidersHorizontal, Store, Truck, Upload, UserCog, UserPlus, Wallet, CalendarCheck, FilePlus2, KeyRound, Factory, Plus, ReceiptText, ShieldCheck, ShoppingCart, ArrowLeftRight, Target } from "lucide-react";

interface Action {
  labelKey: TKey;
  to: string;
  icon: LucideIcon;
  permission: string | string[];
  /** extra English words people may type */
  words: string;
}

/** Things people do (not only pages): found by what they want to do. */
const ACTIONS: Action[] = [
  { labelKey: "search.act.addTarget", to: "/production/targets", icon: Target, permission: "production.targets", words: "target goal objective quota set add create plan new" },
  { labelKey: "search.act.newProduction", to: "/production/new", icon: Factory, permission: "production.record", words: "production report shift record add new enter output create" },
  { labelKey: "search.act.newSale", to: "/sales/new", icon: ShoppingCart, permission: "sales.create", words: "sale order quotation customer add new create" },
  { labelKey: "search.act.newRequest", to: "/procurement/requests/new", icon: FilePlus2, permission: "procurement.request", words: "purchase request buy requisition add new create" },
  { labelKey: "search.act.newOrder", to: "/procurement/orders/new", icon: ReceiptText, permission: "procurement.manage", words: "purchase order supplier buy add new create" },
  { labelKey: "search.act.newTransfer", to: "/transfers/new", icon: ArrowLeftRight, permission: "transfers.request", words: "transfer move stock between sites add new create" },
  { labelKey: "search.act.attendance", to: "/attendance", icon: CalendarCheck, permission: "attendance.record", words: "attendance present absent workers roll call record add new create" },
  { labelKey: "search.act.password", to: "/account/password", icon: KeyRound, permission: "*", words: "password change reset account" },
  { labelKey: "search.act.security", to: "/account/security", icon: ShieldCheck, permission: "*", words: "security 2fa two step passkey fingerprint account" },
  { labelKey: "search.act.receipt", to: "/materials", icon: Boxes, permission: "materials.record", words: "receive receipt delivery raw material cement supplies add new create" },
  { labelKey: "search.act.usage", to: "/materials", icon: PackageMinus, permission: "materials.record", words: "use usage consume issue raw material add new create" },
  { labelKey: "search.act.adjustStock", to: "/stock", icon: SlidersHorizontal, permission: "stock.adjust", words: "adjust correction stock finished goods write off damage add new create" },
  { labelKey: "search.act.stockCount", to: "/stock-counts", icon: ClipboardCheck, permission: "stockcount.record", words: "stock count inventory physical count audit add new create" },
  { labelKey: "search.act.customer", to: "/sales/customers", icon: UserPlus, permission: "customers.manage", words: "customer client buyer add new create" },
  { labelKey: "search.act.delivery", to: "/sales/deliveries", icon: Truck, permission: "deliveries.create", words: "delivery note dispatch deliver truck add new create" },
  { labelKey: "search.act.payment", to: "/sales", icon: HandCoins, permission: "payments.record", words: "payment receive customer paid collect money add new create" },
  { labelKey: "search.act.income", to: "/income", icon: ArrowDownToLine, permission: "income.record", words: "income revenue received money record add new create" },
  { labelKey: "search.act.expense", to: "/expenses", icon: Receipt, permission: "expenses.record", words: "expense cost spend record add new create" },
  { labelKey: "search.act.pettyCash", to: "/petty-cash", icon: Wallet, permission: "pettycash.record", words: "petty cash float advance imprest record add new create" },
  { labelKey: "search.act.budget", to: "/budgets", icon: PiggyBank, permission: "budgets.manage", words: "budget plan allocate add new create" },
  { labelKey: "search.act.supplier", to: "/procurement/suppliers", icon: Store, permission: "procurement.manage", words: "supplier vendor add new create" },
  { labelKey: "search.act.product", to: "/products", icon: ShoppingBag, permission: "catalog.manage", words: "product block paver item catalog add new create price" },
  { labelKey: "search.act.material", to: "/materials/list", icon: Package, permission: "catalog.manage", words: "material raw material item catalog add new create" },
  { labelKey: "search.act.worker", to: "/payroll/workers", icon: UserPlus, permission: "workers.register", words: "worker employee staff register add new hire create" },
  { labelKey: "search.act.payroll", to: "/payroll", icon: HandCoins, permission: "payroll.prepare", words: "payroll wages salary pay period prepare sheet add new create" },
  { labelKey: "search.act.user", to: "/admin/users", icon: UserCog, permission: "users.manage", words: "user account staff login role invite add new create" },
  { labelKey: "search.act.approve", to: "/procurement/requests", icon: CircleCheck, permission: "procurement.approve", words: "approve approval request pending review add new create" },
  { labelKey: "search.act.schedule", to: "/reports/schedules", icon: CalendarClock, permission: "reports.schedule", words: "schedule report email automatic recurring add new create" },
  { labelKey: "search.act.exportData", to: "/admin/data-export", icon: DatabaseBackup, permission: "data.export", words: "export backup download data" },
  { labelKey: "search.act.importData", to: "/admin/import", icon: Upload, permission: "masterdata.manage", words: "import upload excel csv data bulk add new create" },
  { labelKey: "search.act.reports", to: "/reports", icon: FileText, permission: "reports.view", words: "report pdf print summary view" },
];

interface Hit { key: string; label: string; to: string; icon: LucideIcon; kind: "page" | "action"; hay: string }

const norm = (s: string) => s.toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "");

/** Dashboard search: type what you want to do ("add target") and jump to the page that does it. */
export function FunctionSearch({ className }: { className?: string }) {
  const { t } = useT();
  const { can } = useAuth();
  const navigate = useNavigate();
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const box = useRef<HTMLDivElement>(null);

  const index = useMemo<Hit[]>(() => {
    const allowed = (p: string | string[]) => p === "*" || (Array.isArray(p) ? p : [p]).some(can);
    const actions = ACTIONS.filter((a) => allowed(a.permission)).map<Hit>((a) => ({
      key: "a:" + a.to + a.labelKey, label: t(a.labelKey), to: a.to, icon: a.icon, kind: "action", hay: norm(`${t(a.labelKey)} ${a.words}`),
    }));
    const pages = NAV.flatMap((g) => g.items.map((i) => ({ g, i })))
      .filter(({ i }) => (!i.money || can("money.view")) && allowed(i.permission))
      .map<Hit>(({ g, i }) => ({ key: "p:" + i.to, label: t(i.labelKey), to: i.to, icon: i.icon, kind: "page", hay: norm(`${t(i.labelKey)} ${t(g.labelKey)} ${i.to.replace(/[/-]/g, " ")}`) }));
    return [...actions, ...pages];
  }, [can, t]);

  const results = useMemo(() => {
    const words = norm(q).split(/\s+/).filter(Boolean);
    if (!words.length) return [];
    return index
      .filter((h) => words.every((w) => h.hay.includes(w)))
      .sort((a, b) => Number(norm(b.label).startsWith(words[0]!)) - Number(norm(a.label).startsWith(words[0]!)) || (a.kind === b.kind ? 0 : a.kind === "action" ? -1 : 1))
      .slice(0, 9);
  }, [q, index]);

  const go = (h: Hit) => { setOpen(false); setQ(""); navigate(h.to); };
  const onKey = (e: React.KeyboardEvent) => {
    if (e.key === "ArrowDown") { e.preventDefault(); setActive((a) => Math.min(a + 1, results.length - 1)); }
    else if (e.key === "ArrowUp") { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
    else if (e.key === "Enter" && results[active]) { e.preventDefault(); go(results[active]); }
    else if (e.key === "Escape") setOpen(false);
  };

  return (
    <div ref={box} className={cn("relative", className)} onBlur={(e) => { if (!box.current?.contains(e.relatedTarget as Node)) setOpen(false); }}>
      <label htmlFor="function-search" className="sr-only">{t("search.label")}</label>
      <Search className="pointer-events-none absolute top-1/2 left-4 size-[18px] -translate-y-1/2 text-slate-400" aria-hidden />
      <input
        id="function-search"
        type="search"
        role="combobox"
        aria-expanded={open && q.trim() !== ""}
        aria-controls="function-search-list"
        autoComplete="off"
        value={q}
        onChange={(e) => { setQ(e.target.value); setActive(0); setOpen(true); }}
        onFocus={() => setOpen(true)}
        onKeyDown={onKey}
        placeholder={t("search.placeholder")}
        className="w-full rounded-2xl border border-line bg-white py-3 pr-4 pl-11 text-sm text-slate-800 shadow-sm outline-none placeholder:text-slate-400 focus:border-navy-300 focus:ring-2 focus:ring-accent/40"
      />
      {open && q.trim() ? (
        <ul id="function-search-list" role="listbox" className="absolute inset-x-0 z-30 mt-2 max-h-96 overflow-y-auto rounded-2xl border border-line bg-white p-1.5 shadow-xl">
          {results.length === 0 ? <li className="px-3 py-3 text-sm text-slate-500">{t("search.empty", { query: q.trim() })}</li> : results.map((h, i) => {
            const Icon = h.kind === "action" ? Plus : h.icon;
            return (
              <li key={h.key} role="option" aria-selected={i === active}>
                <button
                  type="button"
                  onMouseEnter={() => setActive(i)}
                  onClick={() => go(h)}
                  className={cn("flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm", i === active ? "bg-slate-100" : "hover:bg-slate-50")}
                >
                  <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-navy-800/5 text-navy-800"><Icon className="size-4" aria-hidden /></span>
                  <span className="min-w-0 flex-1 truncate font-medium text-slate-800">{h.label}</span>
                  <span className={cn("inline-flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold", h.kind === "action" ? "bg-accent/20 text-navy-800" : "bg-slate-100 text-slate-500")}>
                    {h.kind === "action" ? <Zap className="size-3" aria-hidden /> : null}{t(h.kind === "action" ? "search.kind.action" : "search.kind.page")}
                  </span>
                  <ArrowRight className="size-4 shrink-0 text-slate-300" aria-hidden />
                </button>
              </li>
            );
          })}
        </ul>
      ) : null}
    </div>
  );
}
