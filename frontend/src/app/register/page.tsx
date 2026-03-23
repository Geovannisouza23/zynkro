"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { registerUser } from "@/lib/api";

export default function RegisterPage() {
  const router = useRouter();
  const [form, setForm] = useState({ name: "", email: "", company: "", password: "" });
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);
    setMessage(null);
    setLoading(true);

    try {
      const result = await registerUser(form);
      localStorage.setItem("zynkro_token", result.token);
      localStorage.setItem("zynkro_user", JSON.stringify(result.user));
      setMessage("Account created. Redirecting to dashboard...");
      setTimeout(() => router.push("/dashboard"), 700);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Registration failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="site-gradient flex min-h-screen items-center justify-center px-6 py-10">
      <section className="card-glass w-full max-w-lg rounded-3xl p-8">
        <h1 className="heading-font text-3xl font-bold text-[#07324a]">Create your account</h1>
        <p className="mt-2 text-sm text-[#4e6a78]">Start automating your business processes today.</p>

        <form onSubmit={onSubmit} className="mt-6 space-y-4">
          <input
            required
            value={form.name}
            onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))}
            className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
            placeholder="Name"
          />
          <input
            required
            type="email"
            value={form.email}
            onChange={(e) => setForm((prev) => ({ ...prev, email: e.target.value }))}
            className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
            placeholder="Work email"
          />
          <input
            required
            value={form.company}
            onChange={(e) => setForm((prev) => ({ ...prev, company: e.target.value }))}
            className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
            placeholder="Company"
          />
          <input
            required
            minLength={8}
            type="password"
            value={form.password}
            onChange={(e) => setForm((prev) => ({ ...prev, password: e.target.value }))}
            className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
            placeholder="Password (8+ characters)"
          />

          <button className="btn-brand w-full rounded-xl py-3 font-semibold" type="submit" disabled={loading}>
            {loading ? "Creating account..." : "Register"}
          </button>

          {message ? <p className="text-sm text-emerald-700">{message}</p> : null}
          {error ? <p className="text-sm text-rose-700">{error}</p> : null}
        </form>

        <p className="mt-5 text-sm text-[#4e6a78]">
          Already registered? <Link href="/login" className="font-semibold text-[#0b5f82]">Login</Link>
        </p>
      </section>
    </main>
  );
}
