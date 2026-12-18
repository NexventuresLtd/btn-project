import { useState } from "react";
import { useSearchParams } from "react-router";
import { ArrowDownToLine, ArrowUpFromLine, ClipboardList } from "lucide-react";
import { Button, Card, DataTable, EmptyState, ErrorState, FilterBar, PageHeader, Pagination, Tabs, useFilters, type Column } from "@/components/ui";
import { useAuth } from "@/auth/AuthProvider";
import { useT } from "@/i18n";
import { formatDate, formatDateTime } from "@/lib/dates";
import { formatQty } from "@/lib/format";
import { useHistory, type HistoryRow, type StockOp } from "@/modules/stock/p2api";
import { allowedOps, StockOpModal } from "@/modules/stock/StockOps";

const TABS = ["in", "out"] as const;
type Direction = (typeof TABS)[number];
const OP: Record<Direction, StockOp> = { in: "receipt", out: "issue" };
const TYPE: Record<Direction, string> = { in: "RECEIPT", out: "ISSUE" };

/** Stock in and stock out, kept simple: one tab each, and one button to record a receipt or an issue. */
export function StockCountsPage() {
  const { t } = useT();
  const { can } = useAuth();
  const { filters, set, pinnedPlant } = useFilters();
  const [params, setParams] = useSearchParams();
  const tab: Direction = params.get("tab") === "out" ? "out" : "in";
  const page = Math.max(1, Number(params.get("page")) || 1);
  const setParam = (key: string, value: string | null) => {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value); else next.delete(key);
    if (key !== "page") next.delete("page");
    setParams(next, { replace: true });
  };
  const list = useHistory({ ...filters, itemKind: "", itemId: "", type: TYPE[tab], userId: "", lotRef: "", page });
  const [recording, setRecording] = useState(false);
  const canRecord = allowedOps(can).includes(OP[tab]);

  const columns: Column<HistoryRow>[] = [
    { key: "date", header: t("common.date"), cell: (r) => <span className="whitespace-nowrap">{formatDate(r.date)}</span> },
    { key: "plant", header: t("common.plant"), hideOnMobile: true, cell: (r) => <span className="whitespace-nowrap">{r.plant}</span> },
    {
      key: "item", header: t("stockcount.io.item"),
      cell: (r) => <div className="min-w-32"><p className="font-medium text-slate-800">{r.item.name}</p><p className="text-xs text-slate-400">{t(`stock.ops.kind.${r.itemKind}`)}<span className="md:hidden"> · {r.plant}</span></p></div>,
    },
    {
      key: "qty", header: t("common.quantity"), align: "right",
      cell: (r) => <span className="tabular font-semibold whitespace-nowrap">{formatQty(Math.abs(r.quantity))} <span className="text-xs font-normal text-slate-400">{r.item.unit}</span></span>,
    },
    { key: "ref", header: t("stockcount.io.reference"), hideOnMobile: true, cell: (r) => <span className="text-sm text-slate-600">{[r.reference, r.supplier ?? r.counterpart].filter(Boolean).join(" · ") || "—"}</span> },
    { key: "note", header: t("stock.movements.col.note"), hideOnMobile: true, className: "max-w-xs", cell: (r) => <span className="line-clamp-2 text-xs text-slate-500">{r.note ?? "—"}</span> },
    { key: "by", header: t("stock.movements.col.by"), hideOnMobile: true, cell: (r) => <div className="text-xs"><p className="text-slate-700">{r.createdBy ?? t("stock.movements.system")}</p><p className="text-slate-400">{formatDateTime(r.createdAt)}</p></div> },
  ];

  return (
    <>
      <PageHeader
        title={t("stockcount.title")}
        description={t("stockcount.subtitle")}
        actions={canRecord ? (
          <Button icon={tab === "in" ? <ArrowDownToLine className="size-4" /> : <ArrowUpFromLine className="size-4" />} onClick={() => setRecording(true)} data-tour="stockcount-new">
            {t(`stockcount.record.${tab}`)}
          </Button>
        ) : undefined}
      />
      <div className="mb-5 flex flex-wrap items-center gap-2">
        <div className="max-w-full overflow-x-auto">
          <Tabs value={tab} onChange={(v) => setParam("tab", v === "in" ? null : v)} tabs={TABS.map((d) => ({ value: d, label: t(`stockcount.tab.${d}`) }))} />
        </div>
      </div>
      <FilterBar filters={filters} onChange={set} pinnedPlant={pinnedPlant} className="mb-5" />
      <Card>
        {list.isError ? (
          <ErrorState error={list.error} retry={() => list.refetch()} />
        ) : (
          <>
            <DataTable columns={columns} rows={list.data?.items} rowKey={(r) => r.id} loading={list.isLoading}
              empty={<EmptyState icon={<ClipboardList />} title={t(`stockcount.io.empty.${tab}`)} />} />
            {list.data ? <Pagination page={list.data.page} pageSize={list.data.pageSize} total={list.data.total} onPage={(p) => setParam("page", String(p))} /> : null}
          </>
        )}
      </Card>
      {recording ? <StockOpModal op={OP[tab]} onClose={() => setRecording(false)} defaultPlantId={filters.plantId} /> : null}
    </>
  );
}
