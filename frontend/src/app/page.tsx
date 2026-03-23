import Link from "next/link";
import { LeadForm } from "@/components/lead-form";

export default function Home() {
  return (
    <div className="site-gradient min-h-screen text-[#0d2230]">
      <header className="sticky top-0 z-20 border-b border-[#cce6ef] bg-[#f4fbfccc] backdrop-blur">
        <nav className="mx-auto flex w-full max-w-6xl items-center justify-between px-6 py-4">
          <p className="heading-font text-xl font-bold text-[#07324a]">Zynkro Tech</p>
          <div className="flex items-center gap-3 text-sm font-medium">
            <Link className="rounded-lg px-3 py-2 hover:bg-[#dff1f6]" href="/login">
              Login
            </Link>
            <Link className="btn-brand rounded-lg px-4 py-2" href="/register">
              Get Started
            </Link>
          </div>
        </nav>
      </header>

      <main className="mx-auto flex w-full max-w-6xl flex-col gap-16 px-6 py-12 sm:py-16">
        <section className="animate-rise grid gap-8 lg:grid-cols-[1.2fr_0.8fr]">
          <div className="space-y-6">
            <p className="inline-flex rounded-full bg-[#d8f5f2] px-4 py-1 text-sm font-semibold text-[#0b5f82]">
              Built for Irish SMEs
            </p>
            <h1 className="heading-font text-4xl font-extrabold leading-tight text-[#06283d] sm:text-5xl">
              Still running your business on spreadsheets?
            </h1>
            <p className="max-w-2xl text-lg text-[#375362]">
              Zynkro Tech helps companies replace manual tasks and disconnected tools with
              automation, custom systems, API integrations, CRM workflows, and practical dashboards.
            </p>
            <div className="flex flex-wrap gap-3">
              <Link href="/register" className="btn-brand rounded-xl px-5 py-3 font-semibold">
                Start Free Consultation
              </Link>
              <a href="#solutions" className="rounded-xl border border-[#7ec6dd] px-5 py-3 font-semibold text-[#0b5f82]">
                View solutions
              </a>
            </div>
          </div>
          <LeadForm />
        </section>

        <section id="problem" className="animate-rise space-y-5">
          <h2 className="heading-font text-3xl font-bold text-[#07324a]">The problem we solve</h2>
          <div className="grid gap-4 md:grid-cols-3">
            <article className="card-glass rounded-2xl p-5"><h3 className="heading-font text-xl">Excel overuse</h3><p className="mt-2 text-[#496474]">Critical operations depend on fragile files and manual updates.</p></article>
            <article className="card-glass rounded-2xl p-5"><h3 className="heading-font text-xl">Manual work</h3><p className="mt-2 text-[#496474]">Teams spend valuable time copying data and chasing approvals.</p></article>
            <article className="card-glass rounded-2xl p-5"><h3 className="heading-font text-xl">Disconnected systems</h3><p className="mt-2 text-[#496474]">Sales, service, and reports live in tools that do not talk to each other.</p></article>
          </div>
        </section>

        <section id="solutions" className="animate-rise space-y-5">
          <h2 className="heading-font text-3xl font-bold text-[#07324a]">Solutions by Zynkro Tech</h2>
          <div className="grid gap-4 md:grid-cols-2">
            <article className="card-glass rounded-2xl p-5">Automation workflows</article>
            <article className="card-glass rounded-2xl p-5">Custom business systems</article>
            <article className="card-glass rounded-2xl p-5">CRM and chatbot solutions</article>
            <article className="card-glass rounded-2xl p-5">API integrations and dashboards</article>
        </div>
        </section>

        <section className="animate-rise grid gap-4 md:grid-cols-3">
          <article className="card-glass rounded-2xl p-5">
            <h3 className="heading-font text-xl">Benefits</h3>
            <p className="mt-2 text-[#496474]">Save time, reduce errors, and scale with cleaner operations.</p>
          </article>
          <article className="card-glass rounded-2xl p-5">
            <h3 className="heading-font text-xl">Use cases</h3>
            <p className="mt-2 text-[#496474]">Replace spreadsheets, automate reports, capture and qualify leads.</p>
          </article>
          <article className="card-glass rounded-2xl p-5">
            <h3 className="heading-font text-xl">Pricing</h3>
            <p className="mt-2 text-[#496474]">Setup fee + monthly subscription based on scope and integrations.</p>
          </article>
        </section>

        <section className="animate-rise grid gap-4 md:grid-cols-2">
          <article className="card-glass rounded-2xl p-6">
            <h3 className="heading-font text-2xl">About</h3>
            <p className="mt-3 text-[#486271]">
              We understand how Irish businesses actually operate day to day. Our approach
              focuses on practical wins first, then scalable architecture.
            </p>
          </article>
          <article className="card-glass rounded-2xl p-6">
            <h3 className="heading-font text-2xl">Contact</h3>
            <p className="mt-3 text-[#486271]">
              Reach our team at <a className="font-semibold text-[#0b5f82]" href="mailto:hello@zynkrotech.ie">hello@zynkrotech.ie</a> to request an automation audit.
            </p>
          </article>
        </section>
      </main>
    </div>
  );
}
