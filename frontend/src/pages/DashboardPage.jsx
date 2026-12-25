import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { Calendar, Loader2, XCircle } from "lucide-react";
import api from "../api";

export default function DashboardPage({ user }) {
  const [records, setRecords] = useState([]);
  const [loading, setLoading] = useState(true);
  const [msg, setMsg] = useState("");

  const load = () => {
    if (!user) { setLoading(false); return; }
    setLoading(true);
    api.get("/bookings/my").then((r) => setRecords(r.data?.data || [])).catch(() => setRecords([])).finally(() => setLoading(false));
  };
  useEffect(() => { load(); }, [user]);

  const handleCancel = async (id) => {
    try {
      await api.put(`/bookings/${id}/cancel`);
      setMsg("Reservation cancelled and dates released.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Could not cancel");
    }
  };

  if (!user) return (
    <div className="mx-auto max-w-3xl px-4 py-16 text-center space-y-4">
      <h1 className="text-2xl font-bold text-white">Sign in to view your Bookings</h1>
      <Link to="/login" className="inline-block rounded-sm px-5 py-2.5 text-sm font-semibold text-white" style={{ backgroundColor: "#d97706" }}>Go to Sign In</Link>
    </div>
  );

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div><h1 className="font-serif text-2xl font-bold text-amber-50">My Reservations</h1><p className="text-sm text-stone-400">{user.name} · {user.userCode}</p></div>
        <Link to="/" className="text-sm underline text-stone-300">Explore Stays</Link>
      </div>
      {msg && <div className="rounded-sm border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-300">{msg}</div>}
      {loading ? <div className="py-12 text-center"><Loader2 className="mx-auto h-6 w-6 animate-spin" /></div> : records.length === 0 ? (
        <div className="rounded-md border border-stone-800 bg-stone-900/40 p-10 text-center text-stone-400">No reservations yet.</div>
      ) : (
        <div className="space-y-4">
          {records.map((rec) => (
            <div key={rec._id} className="rounded-md border border-stone-800 bg-stone-900/60 p-5 flex flex-wrap items-center justify-between gap-3">
              <div>
                <span className="font-mono text-xs text-amber-400">{rec.referenceCode}</span>
                <h3 className="text-base font-semibold text-white">{rec.targetTitle}</h3>
                <p className="text-xs text-stone-400 flex items-center gap-1.5 mt-1">
                  <Calendar className="h-3.5 w-3.5" />
                  {rec.checkIn ? `${rec.checkIn.slice(0, 10)} -> ${rec.checkOut?.slice(0, 10)}` : "Flexible Dates"} · {rec.guests || rec.quantity} Guest(s) · Total ${Number(rec.totalPrice).toFixed(2)}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <span className="rounded-sm bg-stone-800 px-2.5 py-1 text-xs font-medium capitalize text-stone-200">{rec.status}</span>
                {rec.status !== "cancelled" && rec.status !== "completed" && (
                  <button type="button" onClick={() => handleCancel(rec._id)} className="inline-flex items-center gap-1 rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300"><XCircle className="h-3.5 w-3.5" /> Cancel Stay</button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
