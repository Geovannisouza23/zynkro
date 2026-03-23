const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080/api/v1";

type ApiError = {
  error?: string;
  message?: string;
};

async function parseResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const data = (await response.json().catch(() => ({}))) as ApiError;
    throw new Error(data.error || data.message || "Request failed");
  }
  return response.json() as Promise<T>;
}

export type AuthPayload = {
  name?: string;
  email: string;
  company?: string;
  password: string;
};

export type AuthResponse = {
  token: string;
  message: string;
  user: {
    id: string;
    name: string;
    email: string;
    company: string;
  };
};

export type LeadPayload = {
  name: string;
  email: string;
  company: string;
  source?: string;
};

export type DashboardInsights = {
  welcomeMessage: string;
  insight: string;
  estimatedSavings: {
    hoursPerWeek: number;
    costPerMonthEUR: number;
  };
  modules: Array<{ name: string; status: string }>;
};

export async function registerUser(payload: AuthPayload): Promise<AuthResponse> {
  const response = await fetch(`${API_BASE_URL}/auth/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  return parseResponse<AuthResponse>(response);
}

export async function loginUser(payload: AuthPayload): Promise<AuthResponse> {
  const response = await fetch(`${API_BASE_URL}/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  return parseResponse<AuthResponse>(response);
}

export async function captureLead(payload: LeadPayload): Promise<{ message: string }> {
  const response = await fetch(`${API_BASE_URL}/leads`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  return parseResponse<{ message: string }>(response);
}

export async function fetchDashboardInsights(token: string): Promise<DashboardInsights> {
  const response = await fetch(`${API_BASE_URL}/dashboard/insights`, {
    method: "GET",
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  return parseResponse<DashboardInsights>(response);
}
