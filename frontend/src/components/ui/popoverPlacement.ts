import { useLayoutEffect, useState, type CSSProperties, type RefObject } from "react";

const GUTTER = 8;

/**
 * Horizontal placement for a dropdown panel positioned `absolute` inside `anchor` (a `relative` wrapper).
 * The panel lines up with the anchor's right edge (or left edge with `prefer: "left"`), then is shifted so it stays
 * fully on screen; on a narrow phone it shrinks to the screen width minus a small gutter.
 */
export function usePopoverPlacement(anchor: RefObject<HTMLElement | null>, open: boolean, width: number, prefer: "left" | "right" = "right"): CSSProperties {
  const [style, setStyle] = useState<CSSProperties>({});
  useLayoutEffect(() => {
    if (!open) return;
    const place = () => {
      const el = anchor.current;
      if (!el) return;
      const r = el.getBoundingClientRect();
      const vw = document.documentElement.clientWidth;
      const w = Math.min(width, vw - GUTTER * 2);
      const wanted = prefer === "right" ? r.right - w : r.left;
      const left = Math.min(Math.max(wanted, GUTTER), vw - GUTTER - w);
      setStyle({ left: left - r.left, right: "auto", width: w });
    };
    place();
    window.addEventListener("resize", place);
    return () => window.removeEventListener("resize", place);
  }, [anchor, open, width, prefer]);
  return style;
}
