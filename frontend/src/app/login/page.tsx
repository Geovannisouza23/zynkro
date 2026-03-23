"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { loginUser } from "@/lib/api";

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);
    setLoading(true);

    try {
      const result = await loginUser({ email, password });
      localStorage.setItem("zynkro_token", result.token);
      localStorage.setItem("zynkro_user", JSON.stringify(result.user));
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="site-gradient flex min-h-screen items-center justify-center px-6 py-10">
      <section className="card-glass w-full max-w-md rounded-3xl p-8">
        <h1 className="heading-font text-3xl font-bold text-[#07324a]">Welcome back</h1>
        <p className="mt-2 text-sm text-[#4e6a78]">Log in to access your automation dashboard.</p>

        <form onSubmit={onSubmit} className="mt-6 space-y-4">
          <input
            required
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
            placeholder="Email"
          />
          <input
            required
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
            placeholder="Password"
          />
          <button className="btn-brand w-full rounded-xl py-3 font-semibold" type="submit" disabled={loading}>
            {loading ? "Logging in..." : "Login"}
          </button>
          {error ? <p className="text-sm text-rose-700">{error}</p> : null}
        </form>

        <p className="mt-5 text-sm text-[#4e6a78]">
          Need an account? <Link href="/register" className="font-semibold text-[#0b5f82]">Register</Link>
        </p>
      </section>
    </main>
  );
}
