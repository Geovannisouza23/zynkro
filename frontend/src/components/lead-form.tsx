"use client";

import { FormEvent, useState } from "react";
import { captureLead } from "@/lib/api";

const initialState = {
  name: "",
  email: "",
  company: "",
};

export function LeadForm() {
  const [form, setForm] = useState(initialState);
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setLoading(true);
    setMessage(null);
    setError(null);

    try {
      await captureLead({ ...form, source: "marketing-home" });
      setMessage("Thanks. We will contact you within one business day.");
      setForm(initialState);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to capture lead");
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={submit} className="card-glass rounded-3xl p-6 sm:p-8 space-y-4">
      <h3 className="heading-font text-2xl text-[#07324a]">Book your free automation audit</h3>
      <p className="text-sm text-[#45606e]">
        Share your details and we will send a practical roadmap to replace manual workflows.
      </p>

      <input
        required
        value={form.name}
        onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))}
        className="w-full rounded-xl border border-[#b5d8e5] bg-white px-4 py-3 outline-none focus:border-[#0f8bb5]"
        placeholder="Your name"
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
        placeholder="Company name"
      />

      <button
        disabled={loading}
        className="btn-brand w-full rounded-xl px-4 py-3 font-semibold disabled:opacity-70"
        type="submit"
      >
        {loading ? "Submitting..." : "Request free consultation"}
      </button>

      {message ? <p className="text-sm text-emerald-700">{message}</p> : null}
      {error ? <p className="text-sm text-rose-700">{error}</p> : null}
    </form>
  );
}
