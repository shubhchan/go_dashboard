import { FormEvent, useEffect, useState } from "react";
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import {
  AuthSession,
  CalmSession,
  DashboardStats,
  GratitudeLog,
  Habit,
  Journal,
  loadAllData,
  login,
  pushSyncEntry,
  register,
  User,
} from "./api";

type Tab = "overview" | "insights" | "mood" | "journal" | "habits" | "gratitude" | "calm" | "users" | "sync";

export function App() {
  const [session, setSession] = useState<AuthSession | null>(() => {
    const raw = localStorage.getItem("calmly_session");
    return raw ? JSON.parse(raw) : null;
  });

  if (!session) {
    return (
      <AuthScreen
        onAuth={(s) => {
          localStorage.setItem("calmly_session", JSON.stringify(s));
          setSession(s);
        }}
      />
    );
  }

  return (
    <DashboardShell
      session={session}
      onLogout={() => {
        localStorage.removeItem("calmly_session");
        setSession(null);
      }}
    />
  );
}

function AuthScreen({ onAuth }: { onAuth: (s: AuthSession) => void }) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("admin@calmly.app");
  const [password, setPassword] = useState("admin123");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const s = mode === "login" ? await login(email, password) : await register(name, email, password);
      onAuth(s);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Authentication failed");
    } finally {
      setLoading(false);
    }
  }

  async function quickLogin(e: string, p: string) {
    setEmail(e);
    setPassword(p);
    setError(null);
    setLoading(true);
    try {
      const s = await login(e, p);
      onAuth(s);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="auth-shell">
      <div className="auth-card">
        <div className="auth-brand">
          <div className="brand-mark">C</div>
          <div>
            <strong style={{ fontSize: "1.05rem" }}>Calmly</strong>
            <div style={{ fontSize: "0.78rem", color: "var(--outline)" }}>Sanctuary &amp; Admin Console</div>
          </div>
        </div>

        <h1 className="auth-title">{mode === "login" ? "Welcome back" : "Create account"}</h1>
        <p className="auth-subtitle">
          {mode === "login"
            ? "Sign in as an administrator or user to explore your Calmly workspace."
            : "Start tracking moods, journals, habits, and calm sessions."}
        </p>

        {error && <div className="error-box">{error}</div>}

        <form onSubmit={submit}>
          {mode === "register" && (
            <div className="form-row">
              <label htmlFor="name">Name</label>
              <input id="name" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Aarav" />
            </div>
          )}
          <div className="form-row">
            <label htmlFor="email">Email</label>
            <input id="email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </div>
          <div className="form-row">
            <label htmlFor="password">Password</label>
            <input id="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          <button className="btn btn-primary btn-full" type="submit" disabled={loading}>
            {loading ? "Signing in…" : mode === "login" ? "Sign In" : "Create Account"}
          </button>
        </form>

        <div className="role-pills">
          <button className="btn btn-secondary" type="button" onClick={() => quickLogin("admin@calmly.app", "admin123")}>
            Demo Admin
          </button>
          <button className="btn btn-secondary" type="button" onClick={() => quickLogin("aarav@example.com", "user123")}>
            Demo User
          </button>
        </div>

        <p style={{ margin: "1.25rem 0 0", textAlign: "center", fontSize: "0.86rem", color: "var(--on-surface-variant)" }}>
          {mode === "login" ? "New to Calmly? " : "Already have an account? "}
          <button
            type="button"
            onClick={() => setMode(mode === "login" ? "register" : "login")}
            style={{ background: "none", border: "none", color: "var(--primary)", fontWeight: 600, cursor: "pointer", padding: 0 }}
          >
            {mode === "login" ? "Create an account" : "Sign in"}
          </button>
        </p>
      </div>
    </div>
  );
}

function DashboardShell({ session, onLogout }: { session: AuthSession; onLogout: () => void }) {
  const isAdmin = session.user.role === "admin";
  const [tab, setTab] = useState<Tab>("overview");
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [users, setUsers] = useState<User[]>([]);
  const [journals, setJournals] = useState<Journal[]>([]);
  const [habits, setHabits] = useState<Habit[]>([]);
  const [gratitude, setGratitude] = useState<GratitudeLog[]>([]);
  const [calmSessions, setCalmSessions] = useState<CalmSession[]>([]);

  // Sync form state
  const [moodScore, setMoodScore] = useState(4);
  const [note, setNote] = useState("");
  const [syncMessage, setSyncMessage] = useState<string | null>(null);

  async function refresh() {
    const data = await loadAllData(session.token, isAdmin, session.demoMode);
    setStats(data.stats);
    setUsers(data.users);
    setJournals(data.journals);
    setHabits(data.habits);
    setGratitude(data.gratitude);
    setCalmSessions(data.calmSessions);
  }

  useEffect(() => {
    refresh();
  }, []);

  async function handleMoodSubmit(e: FormEvent) {
    e.preventDefault();
    const res = await pushSyncEntry(
      {
        id: `e-${Date.now()}`,
        user_id: session.user.id,
        mood_score: moodScore,
        note: note.trim() || "Quiet check-in",
        updated_at: new Date().toISOString(),
        deleted: false,
      },
      session.demoMode
    );
    setNote("");
    setSyncMessage(`Synced ${res.synced} entry at ${new Date(res.server_time).toLocaleTimeString()}`);
    await refresh();
  }

  const navBtn = (id: Tab, label: string, count?: number) => (
    <button className={`nav-item ${tab === id ? "active" : ""}`} onClick={() => setTab(id)}>
      <span>{label}</span>
      {count !== undefined && <span style={{ fontSize: "0.75rem", opacity: 0.78 }}>{count}</span>}
    </button>
  );

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="auth-brand" style={{ marginBottom: 0, padding: "0 0.4rem" }}>
          <div className="brand-mark">C</div>
          <div>
            <strong style={{ fontSize: "1rem" }}>Calmly</strong>
            <div style={{ fontSize: "0.74rem", color: "var(--outline)" }}>
              {isAdmin ? "Admin Console" : "Personal Space"}
            </div>
          </div>
        </div>

        <div>
          <div className="nav-group-label">Workspace</div>
          <div className="nav-list">
            {navBtn("overview", "Overview")}
            {navBtn("insights", "Insights")}
          </div>
        </div>

        <div>
          <div className="nav-group-label">Calmly Features</div>
          <div className="nav-list">
            {navBtn("mood", "Mood Check-ins", stats?.total_entries)}
            {navBtn("journal", "Journal", journals.length)}
            {navBtn("habits", "Habits", habits.length)}
            {navBtn("gratitude", "Gratitude", gratitude.length)}
            {navBtn("calm", "Calm & Body", calmSessions.length)}
          </div>
        </div>

        {isAdmin && (
          <div>
            <div className="nav-group-label">Administration</div>
            <div className="nav-list">
              {navBtn("users", "Users", users.length)}
              {navBtn("sync", "Sync Engine")}
            </div>
          </div>
        )}

        <div className="sidebar-footer">
          <div className="user-chip">
            <div className="avatar">{session.user.name.slice(0, 1).toUpperCase()}</div>
            <div style={{ minWidth: 0 }}>
              <div style={{ fontSize: "0.88rem", fontWeight: 600, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
                {session.user.name}
              </div>
              <div style={{ fontSize: "0.75rem", color: "var(--outline)" }}>{session.user.role}</div>
            </div>
          </div>
          <button className="btn btn-secondary btn-full" onClick={onLogout}>
            Sign Out
          </button>
        </div>
      </aside>

      <main className="main">
        {session.demoMode && (
          <div className="notice">
            Previewing with local sample data because the Go backend (`localhost:8080`) is not running yet. Install Go and run <code>go run .</code> inside <code>backend/</code> for live SQLite persistence.
          </div>
        )}

        {(tab === "overview" || tab === "insights") && (
          <>
            <div className="page-header">
              <div>
                <h1>{tab === "overview" ? `Good afternoon, ${session.user.name}` : "Wellbeing Insights"}</h1>
                <p>
                  {isAdmin
                    ? "Aggregated Calmly metrics across users, habits, journals, and calm sessions."
                    : "Your calm trends, daily habits, and emotional rhythm."}
                </p>
              </div>
              <span className={`badge ${isAdmin ? "badge-secondary" : "badge-primary"}`}>
                {isAdmin ? "Admin View" : "Member View"}
              </span>
            </div>

            <div className="kpi-grid">
              <div className="card">
                <div className="kpi-label">Average Mood</div>
                <div className="kpi-value">{stats ? stats.avg_mood.toFixed(2) : "—"}</div>
                <div className="kpi-meta">out of 5.0</div>
              </div>
              <div className="card">
                <div className="kpi-label">Calm Minutes</div>
                <div className="kpi-value">{stats ? stats.total_calm_minutes : "—"}</div>
                <div className="kpi-meta">breathwork &amp; rest</div>
              </div>
              <div className="card">
                <div className="kpi-label">Mood Check-ins</div>
                <div className="kpi-value">{stats ? stats.total_entries : "—"}</div>
                <div className="kpi-meta">synced entries</div>
              </div>
              <div className="card">
                <div className="kpi-label">{isAdmin ? "Registered Users" : "Active Habits"}</div>
                <div className="kpi-value">{isAdmin ? stats?.total_users ?? "—" : habits.length}</div>
                <div className="kpi-meta">{isAdmin ? "SQLite accounts" : "daily rituals"}</div>
              </div>
            </div>

            <div className="grid-2">
              <div className="card">
                <h2>Daily Calm Trend</h2>
                <p className="card-sub">Average mood score over the last 7 days</p>
                <div style={{ width: "100%", height: 260 }}>
                  <ResponsiveContainer>
                    <AreaChart data={stats?.daily ?? []}>
                      <defs>
                        <linearGradient id="moodFill" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="#293d2d" stopOpacity={0.28} />
                          <stop offset="95%" stopColor="#293d2d" stopOpacity={0.02} />
                        </linearGradient>
                      </defs>
                      <CartesianGrid strokeDasharray="3 3" stroke="#eee7e2" />
                      <XAxis dataKey="day" />
                      <YAxis domain={[1, 5]} />
                      <Tooltip />
                      <Area type="monotone" dataKey="avg_mood" name="Avg Mood" stroke="#293d2d" strokeWidth={2.5} fill="url(#moodFill)" />
                    </AreaChart>
                  </ResponsiveContainer>
                </div>
              </div>

              <div className="card">
                <h2>Mood Distribution</h2>
                <p className="card-sub">Frequency of check-ins by score (1–5)</p>
                <div style={{ width: "100%", height: 260 }}>
                  <ResponsiveContainer>
                    <BarChart data={stats?.mood_distribution ?? []}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#eee7e2" />
                      <XAxis dataKey="score" />
                      <YAxis />
                      <Tooltip />
                      <Bar dataKey="count" name="Entries" fill="#934a33" radius={[6, 6, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              </div>
            </div>

            <div className="card" style={{ marginTop: "1rem" }}>
              <h2>Feature Adoption</h2>
              <p className="card-sub">Grouped activity across Calmly modules</p>
              <div style={{ width: "100%", height: 220 }}>
                <ResponsiveContainer>
                  <BarChart data={stats?.feature_usage ?? []} layout="vertical" margin={{ left: 16 }}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#eee7e2" />
                    <XAxis type="number" />
                    <YAxis type="category" dataKey="feature" width={85} />
                    <Tooltip />
                    <Bar dataKey="count" name="Activity" fill="#3f5443" radius={[0, 6, 6, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            </div>
          </>
        )}

        {tab === "mood" && (
          <>
            <div className="page-header">
              <div>
                <h1>Mood Check-ins</h1>
                <p>Log a calm score and sync it to the Go backend via <code>POST /api/sync</code>.</p>
              </div>
            </div>
            <div className="card" style={{ maxWidth: 520 }}>
              <h2>New Check-in</h2>
              <p className="card-sub">Idempotent delta sync with timestamp conflict resolution</p>
              <form onSubmit={handleMoodSubmit}>
                <div className="form-row">
                  <label htmlFor="moodScore">Mood Score (1–5)</label>
                  <input
                    id="moodScore"
                    type="number"
                    min={1}
                    max={5}
                    value={moodScore}
                    onChange={(e) => setMoodScore(Number(e.target.value))}
                  />
                </div>
                <div className="form-row">
                  <label htmlFor="moodNote">Reflection note</label>
                  <textarea
                    id="moodNote"
                    rows={3}
                    placeholder="What shaped your calm today?"
                    value={note}
                    onChange={(e) => setNote(e.target.value)}
                  />
                </div>
                <button className="btn btn-primary" type="submit">Sync Entry</button>
                {syncMessage && <div className="status-ok">{syncMessage}</div>}
              </form>
            </div>
          </>
        )}

        {tab === "journal" && (
          <>
            <div className="page-header">
              <div>
                <h1>Journal</h1>
                <p>Reflections and long-form notes synced from Calmly.</p>
              </div>
            </div>
            <div className="grid-cards">
              {journals.map((j) => (
                <div className="card" key={j.id}>
                  <div style={{ display: "flex", justifyContent: "space-between", marginBottom: "0.5rem" }}>
                    <span className="badge badge-tertiary">{j.user_id}</span>
                    <span style={{ fontSize: "0.78rem", color: "var(--outline)" }}>{j.created_at.slice(0, 10)}</span>
                  </div>
                  <h2 style={{ fontSize: "1.2rem" }}>{j.title}</h2>
                  <p style={{ fontSize: "0.92rem", color: "var(--on-surface-variant)", lineHeight: 1.55 }}>{j.content}</p>
                  <div style={{ fontSize: "0.78rem", color: "var(--secondary)", fontWeight: 600 }}>#{j.tags.replace(/,/g, " #")}</div>
                </div>
              ))}
            </div>
          </>
        )}

        {tab === "habits" && (
          <>
            <div className="page-header">
              <div>
                <h1>Habits</h1>
                <p>Daily rituals, categories, and active streaks.</p>
              </div>
            </div>
            <div className="card table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Habit</th>
                    <th>Category</th>
                    <th>User</th>
                    <th>Streak</th>
                    <th>Today</th>
                  </tr>
                </thead>
                <tbody>
                  {habits.map((h) => (
                    <tr key={h.id}>
                      <td style={{ fontWeight: 600 }}>{h.name}</td>
                      <td><span className="badge badge-neutral">{h.category}</span></td>
                      <td>{h.user_id}</td>
                      <td>{h.streak} days</td>
                      <td>
                        <span className={`badge ${h.completed_today ? "badge-primary" : "badge-secondary"}`}>
                          {h.completed_today ? "Done" : "Pending"}
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {tab === "gratitude" && (
          <>
            <div className="page-header">
              <div>
                <h1>Gratitude</h1>
                <p>Prompts and small daily wins recorded by users.</p>
              </div>
            </div>
            <div className="grid-cards">
              {gratitude.map((g) => (
                <div className="card card-soft" key={g.id}>
                  <div style={{ fontSize: "0.78rem", color: "var(--secondary)", fontWeight: 600, marginBottom: "0.4rem" }}>
                    {g.prompt}
                  </div>
                  <p className="serif" style={{ fontSize: "1.2rem", margin: "0 0 0.75rem" }}>“{g.text}”</p>
                  <div style={{ fontSize: "0.78rem", color: "var(--outline)" }}>
                    {g.user_id} · {g.created_at.slice(0, 10)}
                  </div>
                </div>
              ))}
            </div>
          </>
        )}

        {tab === "calm" && (
          <>
            <div className="page-header">
              <div>
                <h1>Calm &amp; Body</h1>
                <p>Breathwork, meditation, body scans, and soundscape sessions.</p>
              </div>
            </div>
            <div className="card table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Session Type</th>
                    <th>User</th>
                    <th>Duration</th>
                    <th>Date</th>
                  </tr>
                </thead>
                <tbody>
                  {calmSessions.map((s) => (
                    <tr key={s.id}>
                      <td><span className="badge badge-primary">{s.kind.replace("_", " ")}</span></td>
                      <td>{s.user_id}</td>
                      <td>{s.duration_minutes} min</td>
                      <td>{s.created_at.slice(0, 10)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {tab === "users" && isAdmin && (
          <>
            <div className="page-header">
              <div>
                <h1>User Directory</h1>
                <p>Admin-only view protected by role check in the Go API.</p>
              </div>
            </div>
            <div className="card table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Name</th>
                    <th>Email</th>
                    <th>Role</th>
                    <th>Last Active</th>
                  </tr>
                </thead>
                <tbody>
                  {users.map((u) => (
                    <tr key={u.id}>
                      <td style={{ fontWeight: 600 }}>{u.name}</td>
                      <td>{u.email}</td>
                      <td>
                        <span className={`badge ${u.role === "admin" ? "badge-secondary" : "badge-neutral"}`}>
                          {u.role}
                        </span>
                      </td>
                      <td>{u.last_active.slice(0, 10)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {tab === "sync" && isAdmin && (
          <>
            <div className="page-header">
              <div>
                <h1>Sync Engine</h1>
                <p>Monitor incremental delta sync endpoints used by Calmly clients.</p>
              </div>
            </div>
            <div className="grid-cards">
              <div className="card">
                <h2>GET /api/sync</h2>
                <p className="card-sub">Returns rows updated after <code>?since=&lt;RFC3339&gt;</code> plus tombstones for soft deletes.</p>
                <span className="badge badge-primary">Indexed on updated_at</span>
              </div>
              <div className="card">
                <h2>POST /api/sync</h2>
                <p className="card-sub">Accepts batched upserts inside a SQLite transaction; newer timestamps win.</p>
                <span className="badge badge-tertiary">WAL mode enabled</span>
              </div>
            </div>
          </>
        )}
      </main>
    </div>
  );
}

export default App;
