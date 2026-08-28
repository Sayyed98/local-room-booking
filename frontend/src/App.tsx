import { FormEvent, useEffect, useState } from "react";
import { api, Property, Room, User } from "./api";

type View = "search" | "account" | "owner";

const emptyProperty = { name: "", description: "", address_line: "", city: "", state: "", country: "India", postal_code: "" };
const emptyRoom = { name: "", description: "", room_type: "", max_guests: 1, total_units: 1, base_price: 1, currency: "INR" };

export default function App() {
  const [view, setView] = useState<View>("search");
  const [token, setToken] = useState(localStorage.getItem("access_token") ?? "");
  const [user, setUser] = useState<User | null>(null);
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!token) return;
    api.me(token).then(setUser).catch(() => { localStorage.removeItem("access_token"); setToken(""); });
  }, [token]);

  function signedIn(nextToken: string) {
    localStorage.setItem("access_token", nextToken);
    setToken(nextToken);
    setMessage("Signed in successfully.");
    setView("search");
  }

  return <main>
    <header>
      <div><strong>StayLocal</strong><span> Room booking</span></div>
      <nav>
        <button onClick={() => setView("search")}>Find rooms</button>
        {user?.roles.includes("owner") && <button onClick={() => setView("owner")}>Owner dashboard</button>}
        <button onClick={() => setView("account")}>{user ? "Account" : "Sign in"}</button>
        {user && <button onClick={() => { localStorage.removeItem("access_token"); setToken(""); setUser(null); }}>Sign out</button>}
      </nav>
    </header>
    {message && <p className="notice">{message}</p>}
    {view === "search" && <Search />}
    {view === "account" && <Account onSignedIn={signedIn} onMessage={setMessage} />}
    {view === "owner" && <Owner token={token} user={user} onMessage={setMessage} />}
  </main>;
}

function Search() {
  const [city, setCity] = useState("");
  const [guests, setGuests] = useState("1");
  const [rooms, setRooms] = useState<Room[]>([]);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setError("");
    try { setRooms((await api.rooms(city, guests)).rooms); } catch (err) { setError((err as Error).message); }
  }

  return <section><h1>Find a room nearby</h1><p>Search active rooms by city and required guest capacity.</p>
    <form className="search" onSubmit={submit}><input placeholder="City, e.g. Delhi" value={city} onChange={e => setCity(e.target.value)} /><input type="number" min="1" value={guests} onChange={e => setGuests(e.target.value)} /><button>Search</button></form>
    {error && <p className="error">{error}</p>}
    <div className="grid">{rooms.map(room => <article key={room.id}><h2>{room.name}</h2><p>{room.property_name} · {room.city}</p><p>{room.description || room.room_type}</p><strong>{room.currency} {room.base_price} / night</strong><small>Up to {room.max_guests} guests</small></article>)}</div>
  </section>;
}

function Account({ onSignedIn, onMessage }: { onSignedIn: (token: string) => void; onMessage: (message: string) => void }) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [error, setError] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setError(""); const data = Object.fromEntries(new FormData(event.currentTarget).entries()) as Record<string, string>;
    try {
      if (mode === "register") { await api.register(data); onMessage("Account created. Please sign in."); setMode("login"); return; }
      const tokens = await api.login(data.email, data.password); onSignedIn(tokens.access_token);
    } catch (err) { setError((err as Error).message); }
  }
  return <section className="panel"><h1>{mode === "login" ? "Sign in" : "Create an account"}</h1><form onSubmit={submit}>
    {mode === "register" && <><input name="first_name" placeholder="First name" required /><input name="last_name" placeholder="Last name" required /><input name="phone" placeholder="Phone (optional)" /><select name="role" defaultValue="customer"><option value="customer">Customer</option><option value="owner">Room owner</option></select></>}
    <input name="email" type="email" placeholder="Email" required /><input name="password" type="password" minLength={8} placeholder="Password (8+ characters)" required /><button>{mode === "login" ? "Sign in" : "Create account"}</button>
  </form>{error && <p className="error">{error}</p>}<button className="link" onClick={() => setMode(mode === "login" ? "register" : "login")}>{mode === "login" ? "Need an account? Register" : "Already registered? Sign in"}</button></section>;
}

function Owner({ token, user, onMessage }: { token: string; user: User | null; onMessage: (message: string) => void }) {
  const [properties, setProperties] = useState<Property[]>([]); const [selected, setSelected] = useState(""); const [error, setError] = useState("");
  useEffect(() => { if (token && user?.roles.includes("owner")) api.properties(token).then(result => setProperties(result.properties)).catch(err => setError(err.message)); }, [token, user]);
  if (!token || !user?.roles.includes("owner")) return <section><h1>Owner dashboard</h1><p className="error">Sign in with an owner account to manage inventory.</p></section>;
  async function propertySubmit(event: FormEvent<HTMLFormElement>) { event.preventDefault(); try { const property = await api.createProperty(token, Object.fromEntries(new FormData(event.currentTarget).entries()) as Record<string, string>); setProperties([property, ...properties]); setSelected(property.id); event.currentTarget.reset(); onMessage("Property created."); } catch (err) { setError((err as Error).message); } }
  async function roomSubmit(event: FormEvent<HTMLFormElement>) { event.preventDefault(); if (!selected) { setError("Select a property first."); return; } try { await api.createRoom(token, selected, Object.fromEntries(new FormData(event.currentTarget).entries()) as Record<string, string | number>); event.currentTarget.reset(); onMessage("Room created."); } catch (err) { setError((err as Error).message); } }
  return <section><h1>Owner dashboard</h1>{error && <p className="error">{error}</p>}<div className="forms"><form className="panel" onSubmit={propertySubmit}><h2>Add property</h2>{Object.entries(emptyProperty).map(([key, value]) => <input key={key} name={key} placeholder={key.replace(/_/g, " ")} defaultValue={value} required={key !== "description"} />)}<button>Create property</button></form>
    <form className="panel" onSubmit={roomSubmit}><h2>Add room</h2><select value={selected} onChange={e => setSelected(e.target.value)} required><option value="">Select property</option>{properties.map(p => <option key={p.id} value={p.id}>{p.name} — {p.city}</option>)}</select>{Object.entries(emptyRoom).map(([key, value]) => <input key={key} name={key} placeholder={key.replace(/_/g, " ")} type={typeof value === "number" ? "number" : "text"} defaultValue={value} min={typeof value === "number" ? 1 : undefined} required />)}<button>Create room</button></form></div></section>;
}
