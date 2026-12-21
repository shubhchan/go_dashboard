const API_BASE = import.meta.env.VITE_API_URL ?? "http://localhost:8080/api";

export interface User {
  id: string;
  name: string;
  email: string;
  created_at: string;
}

export interface Entry {
  id: string;
  user_id: string;
  mood_score: number;
  note: string;
  updated_at: string;
  deleted: boolean;
}

export interface DailyPoint {
  day: string;
  entries_count: number;
  avg_mood: number;
}

export interface DashboardStats {
  total_users: number;
  total_entries: number;
  avg_mood: number;
  daily: DailyPoint[];
}

export async function fetchStats(): Promise<DashboardStats> {
  const res = await fetch(`${API_BASE}/stats`);
  if (!res.ok) throw new Error(`Failed to fetch stats: ${res.status}`);
  return res.json();
}

export async function fetchUsers(): Promise<User[]> {
  const res = await fetch(`${API_BASE}/users`);
  if (!res.ok) throw new Error(`Failed to fetch users: ${res.status}`);
  return res.json();
}

export async function pushSyncEntry(entry: Entry): Promise<{ synced: number; server_time: string }> {
  const res = await fetch(`${API_BASE}/sync`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ entries: [entry] }),
  });
  if (!res.ok) throw new Error(`Sync push failed: ${res.status}`);
  return res.json();
}
