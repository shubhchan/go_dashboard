const API_BASE = import.meta.env.VITE_API_URL ?? "http://localhost:8080/api";

export interface User {
  id: string;
  name: string;
  email: string;
  role: "admin" | "user";
  created_at: string;
  last_active: string;
}

export interface Entry {
  id: string;
  user_id: string;
  mood_score: number;
  note: string;
  updated_at: string;
  deleted: boolean;
}

export interface Journal {
  id: string;
  user_id: string;
  title: string;
  content: string;
  tags: string;
  created_at: string;
}

export interface Habit {
  id: string;
  user_id: string;
  name: string;
  category: string;
  streak: number;
  completed_today: boolean;
  created_at: string;
}

export interface GratitudeLog {
  id: string;
  user_id: string;
  prompt: string;
  text: string;
  created_at: string;
}

export interface CalmSession {
  id: string;
  user_id: string;
  kind: string;
  duration_minutes: number;
  created_at: string;
}

export interface DailyPoint {
  day: string;
  entries_count: number;
  avg_mood: number;
}

export interface MoodBucket {
  score: number;
  count: number;
}

export interface FeatureUsage {
  feature: string;
  count: number;
}

export interface DashboardStats {
  total_users: number;
  total_entries: number;
  total_journals: number;
  total_habits: number;
  total_gratitudes: number;
  total_calm_minutes: number;
  avg_mood: number;
  daily: DailyPoint[];
  mood_distribution: MoodBucket[];
  feature_usage: FeatureUsage[];
}

export interface AuthSession {
  token: string;
  user: User;
  demoMode?: boolean;
}

// Rich fallback dataset matching the Go SQLite seed so the UI works even before Go is installed.
export const DEMO_USERS: User[] = [
  { id: "u-admin", name: "Calmly Admin", email: "admin@calmly.app", role: "admin", created_at: "2026-12-09T08:00:00Z", last_active: "2026-12-21T10:30:00Z" },
  { id: "u-1", name: "Aarav", email: "aarav@example.com", role: "user", created_at: "2026-12-10T08:00:00Z", last_active: "2026-12-21T09:50:00Z" },
  { id: "u-2", name: "Maya", email: "maya@example.com", role: "user", created_at: "2026-12-11T08:00:00Z", last_active: "2026-12-21T08:15:00Z" },
  { id: "u-3", name: "Liam", email: "liam@example.com", role: "user", created_at: "2026-12-12T08:00:00Z", last_active: "2026-12-20T21:40:00Z" },
];

export const DEMO_STATS: DashboardStats = {
  total_users: 4,
  total_entries: 21,
  total_journals: 3,
  total_habits: 4,
  total_gratitudes: 3,
  total_calm_minutes: 294,
  avg_mood: 3.76,
  daily: [
    { day: "Dec 15", entries_count: 3, avg_mood: 3.3 },
    { day: "Dec 16", entries_count: 3, avg_mood: 3.6 },
    { day: "Dec 17", entries_count: 3, avg_mood: 3.2 },
    { day: "Dec 18", entries_count: 3, avg_mood: 4.0 },
    { day: "Dec 19", entries_count: 3, avg_mood: 4.1 },
    { day: "Dec 20", entries_count: 3, avg_mood: 3.9 },
    { day: "Dec 21", entries_count: 3, avg_mood: 4.2 },
  ],
  mood_distribution: [
    { score: 1, count: 1 },
    { score: 2, count: 2 },
    { score: 3, count: 5 },
    { score: 4, count: 8 },
    { score: 5, count: 5 },
  ],
  feature_usage: [
    { feature: "Mood", count: 21 },
    { feature: "Journal", count: 14 },
    { feature: "Habits", count: 18 },
    { feature: "Gratitude", count: 11 },
    { feature: "Calm", count: 16 },
  ],
};

export const DEMO_JOURNALS: Journal[] = [
  { id: "j-1", user_id: "u-1", title: "Slowing down this week", content: "Noticed I feel steadier when I start the morning without checking notifications.", tags: "morning, focus", created_at: "2026-12-21T07:20:00Z" },
  { id: "j-2", user_id: "u-2", title: "Evening reflection", content: "A 10-minute walk under the trees completely reset my stress levels.", tags: "walk, nature", created_at: "2026-12-20T19:45:00Z" },
  { id: "j-3", user_id: "u-3", title: "Boundaries at work", content: "Saying no to one extra meeting gave me space to finish deep work calmly.", tags: "work, balance", created_at: "2026-12-19T18:10:00Z" },
];

export const DEMO_HABITS: Habit[] = [
  { id: "h-1", user_id: "u-1", name: "Morning Breathwork (5m)", category: "mindfulness", streak: 14, completed_today: true, created_at: "2026-12-01T00:00:00Z" },
  { id: "h-2", user_id: "u-1", name: "No Screens Before Bed", category: "sleep", streak: 6, completed_today: false, created_at: "2026-12-05T00:00:00Z" },
  { id: "h-3", user_id: "u-2", name: "Outdoor Walk (20m)", category: "movement", streak: 9, completed_today: true, created_at: "2026-12-08T00:00:00Z" },
  { id: "h-4", user_id: "u-3", name: "Evening Gratitude Note", category: "mindfulness", streak: 4, completed_today: true, created_at: "2026-12-12T00:00:00Z" },
];

export const DEMO_GRATITUDE: GratitudeLog[] = [
  { id: "g-1", user_id: "u-1", prompt: "What made you smile today?", text: "A quiet cup of tea while watching the rain.", created_at: "2026-12-21T08:00:00Z" },
  { id: "g-2", user_id: "u-2", prompt: "Who supported you recently?", text: "My friend checking in before my presentation.", created_at: "2026-12-20T20:10:00Z" },
  { id: "g-3", user_id: "u-3", prompt: "One small win today", text: "Taking a proper lunch break away from my desk.", created_at: "2026-12-19T14:20:00Z" },
];

export const DEMO_CALM_SESSIONS: CalmSession[] = [
  { id: "cs-1", user_id: "u-1", kind: "breathwork", duration_minutes: 10, created_at: "2026-12-21T07:05:00Z" },
  { id: "cs-2", user_id: "u-2", kind: "meditation", duration_minutes: 15, created_at: "2026-12-20T21:00:00Z" },
  { id: "cs-3", user_id: "u-3", kind: "body_scan", duration_minutes: 12, created_at: "2026-12-20T18:30:00Z" },
  { id: "cs-4", user_id: "u-1", kind: "soundscape", duration_minutes: 25, created_at: "2026-12-19T22:15:00Z" },
];

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}`, "Content-Type": "application/json" };
}

export async function login(email: string, password: string): Promise<AuthSession> {
  try {
    const res = await fetch(`${API_BASE}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || "Invalid credentials");
    }
    return await res.json();
  } catch (err) {
    // Graceful preview fallback when the Go backend is not running locally.
    if (err instanceof TypeError) {
      const match = DEMO_USERS.find((u) => u.email.toLowerCase() === email.trim().toLowerCase());
      if (match && (password === "admin123" || password === "user123")) {
        return { token: "demo-token", user: match, demoMode: true };
      }
      throw new Error("Backend offline. Use demo buttons (admin@calmly.app / admin123 or aarav@example.com / user123).");
    }
    throw err;
  }
}

export async function register(name: string, email: string, password: string): Promise<AuthSession> {
  const res = await fetch(`${API_BASE}/auth/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, email, password }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || "Registration failed");
  }
  return res.json();
}

export async function loadAllData(token: string, isAdmin: boolean, demoMode?: boolean) {
  if (demoMode) {
    return {
      stats: DEMO_STATS,
      users: isAdmin ? DEMO_USERS : [],
      journals: DEMO_JOURNALS,
      habits: DEMO_HABITS,
      gratitude: DEMO_GRATITUDE,
      calmSessions: DEMO_CALM_SESSIONS,
    };
  }
  const headers = authHeaders(token);
  const [stats, journals, habits, gratitude, calmSessions, users] = await Promise.all([
    fetch(`${API_BASE}/insights`).then((r) => r.json()),
    fetch(`${API_BASE}/journals`).then((r) => r.json()),
    fetch(`${API_BASE}/habits`).then((r) => r.json()),
    fetch(`${API_BASE}/gratitude`).then((r) => r.json()),
    fetch(`${API_BASE}/calm-sessions`).then((r) => r.json()),
    isAdmin ? fetch(`${API_BASE}/users`, { headers }).then((r) => (r.ok ? r.json() : [])) : Promise.resolve([]),
  ]);
  return { stats, users, journals, habits, gratitude, calmSessions };
}

export async function pushSyncEntry(entry: Entry, demoMode?: boolean): Promise<{ synced: number; server_time: string }> {
  if (demoMode) {
    return { synced: 1, server_time: new Date().toISOString() };
  }
  const res = await fetch(`${API_BASE}/sync`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ entries: [entry] }),
  });
  if (!res.ok) throw new Error(`Sync push failed: ${res.status}`);
  return res.json();
}
