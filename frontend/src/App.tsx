import { FormEvent, useEffect, useState } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import {
  DashboardStats,
  fetchStats,
  fetchUsers,
  pushSyncEntry,
  User,
} from "./api";

export function App() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [users, setUsers] = useState<User[]>([]);
  const [error, setError] = useState<string | null>(null);

  const [selectedUser, setSelectedUser] = useState("u-1");
  const [moodScore, setMoodScore] = useState(4);
  const [note, setNote] = useState("");
  const [syncing, setSyncing] = useState(false);
  const [syncMessage, setSyncMessage] = useState<string | null>(null);

  async function loadDashboard() {
    try {
      setError(null);
      const [s, u] = await Promise.all([fetchStats(), fetchUsers()]);
      setStats(s);
      setUsers(u);
      if (u.length > 0 && !u.some((item) => item.id === selectedUser)) {
        setSelectedUser(u[0].id);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load data");
    }
  }

  useEffect(() => {
    loadDashboard();
  }, []);

  async function handleSyncSubmit(e: FormEvent) {
    e.preventDefault();
    setSyncing(true);
    setSyncMessage(null);
    try {
      const id = `e-${Date.now()}`;
      const result = await pushSyncEntry({
        id,
        user_id: selectedUser,
        mood_score: moodScore,
        note: note.trim() || "Synced from dashboard",
        updated_at: new Date().toISOString(),
        deleted: false,
      });
      setNote("");
      setSyncMessage(`Synced ${result.synced} entry at ${result.server_time}`);
      await loadDashboard();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to sync entry");
    } finally {
      setSyncing(false);
    }
  }

  return (
    <div className="page">
      <header className="header">
        <h1>Calmly Go Dashboard</h1>
        <p className="muted">
          React frontend connected to Go (<code>chi</code> + SQLite) API
        </p>
      </header>

      {error && <div className="error">{error}</div>}

      <section className="grid">
        <div className="card">
          <div className="stat-label">Total Users</div>
          <div className="stat-value">{stats ? stats.total_users : "—"}</div>
        </div>
        <div className="card">
          <div className="stat-label">Synced Entries</div>
          <div className="stat-value">{stats ? stats.total_entries : "—"}</div>
        </div>
        <div className="card">
          <div className="stat-label">Average Mood</div>
          <div className="stat-value">
            {stats ? stats.avg_mood.toFixed(2) : "—"}
          </div>
        </div>
      </section>

      <section className="card">
        <h2>Daily Average Mood (last 30 days)</h2>
        <div style={{ width: "100%", height: 260 }}>
          <ResponsiveContainer>
            <BarChart data={stats?.daily ?? []}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e8edf0" />
              <XAxis dataKey="day" />
              <YAxis domain={[0, 5]} />
              <Tooltip />
              <Bar dataKey="avg_mood" name="Avg Mood" fill="#1f6f5b" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </section>

      <div className="two-col">
        <section className="card">
          <h2>Users</h2>
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Name</th>
                <th>Email</th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => (
                <tr key={u.id}>
                  <td>{u.id}</td>
                  <td>{u.name}</td>
                  <td>{u.email}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>

        <section className="card">
          <h2>Test Delta Sync (POST /api/sync)</h2>
          <form onSubmit={handleSyncSubmit}>
            <div className="form-row">
              <label htmlFor="user">User</label>
              <select
                id="user"
                value={selectedUser}
                onChange={(e) => setSelectedUser(e.target.value)}
              >
                {users.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.name} ({u.id})
                  </option>
                ))}
              </select>
            </div>
            <div className="form-row">
              <label htmlFor="mood">Mood Score (1–5)</label>
              <input
                id="mood"
                type="number"
                min={1}
                max={5}
                value={moodScore}
                onChange={(e) => setMoodScore(Number(e.target.value))}
              />
            </div>
            <div className="form-row">
              <label htmlFor="note">Note</label>
              <input
                id="note"
                type="text"
                placeholder="Evening walk..."
                value={note}
                onChange={(e) => setNote(e.target.value)}
              />
            </div>
            <button type="submit" disabled={syncing}>
              {syncing ? "Syncing..." : "Push Entry"}
            </button>
            {syncMessage && <p className="status">{syncMessage}</p>}
          </form>
        </section>
      </div>
    </div>
  );
}

export default App;
