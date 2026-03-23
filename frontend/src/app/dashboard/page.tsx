"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { DashboardInsights, fetchDashboardInsights } from "@/lib/api";

type StoredUser = {
  name: string;
  company: string;
};

export default function DashboardPage() {
  const router = useRouter();
  const [user] = useState<StoredUser | null>(() => {
    if (typeof window === "undefined") {
      return null;
    }
    const raw = localStorage.getItem("zynkro_user");
    return raw ? (JSON.parse(raw) as StoredUser) : null;
  });
  const [insights, setInsights] = useState<DashboardInsights | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const token = localStorage.getItem("zynkro_token");
    const userRaw = localStorage.getItem("zynkro_user");

    if (!token || !userRaw) {
      router.push("/login");
      return;
    }

    fetchDashboardInsights(token)
      .then(setInsights)
      .catch((err) => {
        setError(err instanceof Error ? err.message : "Failed to load dashboard");
      });
  }, [router]);

  const logout = () => {
    localStorage.removeItem("zynkro_token");
    localStorage.removeItem("zynkro_user");
    router.push("/");
  };

  return (
    <main className="site-gradient min-h-screen px-6 py-10">
      <section className="mx-auto w-full max-w-6xl space-y-6">
        <div className="card-glass flex flex-wrap items-center justify-between gap-4 rounded-3xl p-6">
          <div>
            <p className="text-sm font-semibold text-[#0b5f82]">Zynkro Tech Dashboard</p>
            <h1 className="heading-font text-3xl font-bold text-[#07324a]">
              {insights?.welcomeMessage || `Welcome, ${user?.name || "User"}`}
            </h1>
            <p className="mt-1 text-sm text-[#486271]">{user?.company}</p>
          </div>
          <div className="flex gap-2">
            <button onClick={logout} className="rounded-lg border border-[#80c7de] px-4 py-2 font-semibold text-[#0b5f82]">
              Logout
            </button>
            <Link className="btn-brand rounded-lg px-4 py-2 font-semibold" href="mailto:hello@zynkrotech.ie">
              Book consultation
            </Link>
          </div>
        </div>

        <div className="grid gap-4 md:grid-cols-2">
          <article className="card-glass rounded-2xl p-6">
            <h2 className="heading-font text-2xl text-[#07324a]">Business insight</h2>
            <p className="mt-3 text-[#3f5a69]">
              {insights?.insight || "You may be losing 10+ hours per week using manual processes"}
            </p>
          </article>
          <article className="card-glass rounded-2xl p-6">
            <h2 className="heading-font text-2xl text-[#07324a]">Estimated savings</h2>
            <p className="mt-3 text-[#3f5a69]">
              {insights
                ? `${insights.estimatedSavings.hoursPerWeek} hours/week and approximately EUR ${insights.estimatedSavings.costPerMonthEUR}/month`
                : "Analyzing your baseline process performance..."}
            </p>
          </article>
        </div>

        <div className="grid gap-4 md:grid-cols-3">
          {(insights?.modules || [
            { name: "CRM preview", status: "ready" },
            { name: "Automation preview", status: "ready" },
            { name: "Reports dashboard", status: "ready" },
          ]).map((module) => (
            <article className="card-glass rounded-2xl p-6" key={module.name}>
              <p className="text-sm font-semibold uppercase tracking-wide text-[#0b5f82]">{module.status}</p>
              <h3 className="heading-font mt-2 text-xl text-[#07324a]">{module.name}</h3>
            </article>
          ))}
        </div>

        <div className="card-glass rounded-2xl p-6">
          <h2 className="heading-font text-2xl text-[#07324a]">Next action</h2>
          <p className="mt-2 text-[#3f5a69]">Request a full automation audit to prioritize integrations and eliminate spreadsheet-heavy workflows.</p>
          <div className="mt-4 flex flex-wrap gap-3">
            <Link href="mailto:hello@zynkrotech.ie?subject=Consultation%20Request" className="btn-brand rounded-lg px-4 py-2 font-semibold">
              Book consultation
            </Link>
            <Link href="mailto:hello@zynkrotech.ie?subject=Automation%20Audit%20Request" className="rounded-lg border border-[#80c7de] px-4 py-2 font-semibold text-[#0b5f82]">
              Request automation audit
            </Link>
          </div>
          {error ? <p className="mt-3 text-sm text-rose-700">{error}</p> : null}
        </div>
      </section>
    </main>
  );
}
