import { useEffect } from "react";
import { Link, NavLink, useNavigate } from "react-router";
import { ArrowLeft } from "lucide-react";
import { useAuth } from "@/auth/AuthProvider";
import { useBranding } from "@/branding";
import { useT, type TKey } from "@/i18n";
import { formatDate } from "@/lib/dates";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";

export type LegalDoc = "terms" | "privacy";

/** Bump when the wording of either document changes. */
export const LEGAL_UPDATED = "2026-11-30";

const SECTIONS = [1, 2, 3, 4, 5, 6, 7, 8] as const;

/** Public Terms of use / Privacy policy: readable before signing in, from the sign-in screen and the account menu. */
export function LegalPage({ doc }: { doc: LegalDoc }) {
  const { t } = useT();
  const { user } = useAuth();
  const b = useBranding();
  const navigate = useNavigate();
  const company = b.legalName;
  const title = t(`legal.${doc}.title` as TKey);
  useEffect(() => {
    document.title = `${title} · ${b.name}`;
  }, [title, b.name]);
  const back = () => (window.history.length > 1 ? navigate(-1) : navigate(user ? "/" : "/login"));
  const tab = ({ isActive }: { isActive: boolean }) =>
    `rounded-lg px-3 py-1.5 text-sm font-medium ${isActive ? "bg-navy-900 text-white" : "text-slate-600 hover:bg-slate-100"}`;

  return (
    <div className="min-h-svh bg-slate-50">
      <header className="sticky top-0 z-10 border-b border-line bg-white/95 backdrop-blur">
        <div className="mx-auto flex max-w-3xl flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3 sm:flex-nowrap sm:px-6">
          <Link to={user ? "/" : "/login"} className="shrink-0"><img src={b.logoLightUrl} alt={b.name} className="h-8 w-auto max-w-[10rem] object-contain" /></Link>
          <nav className="order-last flex w-full items-center gap-1 sm:order-none sm:ml-auto sm:w-auto" aria-label={t("legal.contents")}>
            <NavLink to="/terms" className={tab}>{t("legal.terms.title")}</NavLink>
            <NavLink to="/privacy" className={tab}>{t("legal.privacy.title")}</NavLink>
          </nav>
          <LanguageSwitcher className="ml-auto sm:ml-0" />
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-4 py-8 sm:px-6 sm:py-12">
        <button onClick={back} className="mb-6 inline-flex items-center gap-1.5 text-sm font-medium text-slate-500 hover:text-slate-900">
          <ArrowLeft className="size-4" /> {user ? t("legal.back") : t("legal.backToSignIn")}
        </button>
        <article className="rounded-2xl border border-line bg-white p-6 sm:p-10">
          <h1 className="text-3xl font-bold tracking-tight text-slate-900">{title}</h1>
          <p className="mt-2 text-sm text-slate-500">{t("legal.updated", { date: formatDate(LEGAL_UPDATED) })}</p>
          <p className="mt-6 text-[15px] leading-relaxed text-slate-700">{t(`legal.${doc}.intro` as TKey, { company })}</p>

          <nav aria-label={t("legal.contents")} className="mt-8 rounded-xl bg-slate-50 p-4">
            <p className="text-xs font-semibold tracking-wide text-slate-500 uppercase">{t("legal.contents")}</p>
            <ol className="mt-2 grid gap-x-6 gap-y-1 text-sm sm:grid-cols-2">
              {SECTIONS.map((n) => (
                <li key={n}><a href={`#s${n}`} className="text-navy-700 hover:underline">{n}. {t(`legal.${doc}.s${n}.title` as TKey)}</a></li>
              ))}
            </ol>
          </nav>

          {SECTIONS.map((n) => (
            <section key={n} id={`s${n}`} className="mt-8 scroll-mt-20">
              <h2 className="text-lg font-semibold text-slate-900">{n}. {t(`legal.${doc}.s${n}.title` as TKey)}</h2>
              {t(`legal.${doc}.s${n}.body` as TKey, { company }).split(/\n\n+/).map((p, i) => (
                <p key={i} className="mt-3 text-[15px] leading-relaxed text-slate-700">{p}</p>
              ))}
            </section>
          ))}
        </article>
        <p className="mt-6 text-center text-xs text-slate-400">© {new Date().getFullYear()} {company}</p>
      </main>
    </div>
  );
}
