const userServiceURL = import.meta.env.VITE_USER_SERVICE_URL ?? "http://localhost:8081";
const roomServiceURL = import.meta.env.VITE_ROOM_SERVICE_URL ?? "http://localhost:8082";

export type User = { id: string; email: string; first_name: string; last_name: string; roles: string[] };
export type Property = { id: string; name: string; city: string; status: string };
export type Room = { id: string; property_id: string; property_name?: string; city?: string; name: string; description: string; room_type: string; max_guests: number; total_units: number; base_price: number; currency: string };

async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(url, { headers: { "Content-Type": "application/json", ...options.headers }, ...options });
  if (!response.ok) {
    const body = await response.json().catch(() => ({ error: "Request failed" }));
    throw new Error(body.error ?? "Request failed");
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export const api = {
  register: (payload: Record<string, string>) => request<User>(`${userServiceURL}/api/v1/auth/register`, { method: "POST", body: JSON.stringify(payload) }),
  login: (email: string, password: string) => request<{ access_token: string; refresh_token: string }>(`${userServiceURL}/api/v1/auth/login`, { method: "POST", body: JSON.stringify({ email, password }) }),
  me: (token: string) => request<User>(`${userServiceURL}/api/v1/users/me`, { headers: { Authorization: `Bearer ${token}` } }),
  rooms: (city: string, guests: string) => request<{ rooms: Room[] }>(`${roomServiceURL}/api/v1/rooms?${new URLSearchParams({ city, guests })}`),
  properties: (token: string) => request<{ properties: Property[] }>(`${roomServiceURL}/api/v1/properties/mine`, { headers: { Authorization: `Bearer ${token}` } }),
  createProperty: (token: string, payload: Record<string, string>) => request<Property>(`${roomServiceURL}/api/v1/properties`, { method: "POST", headers: { Authorization: `Bearer ${token}` }, body: JSON.stringify(payload) }),
  createRoom: (token: string, propertyID: string, payload: Record<string, string | number>) => {
    const numericFields = ["max_guests", "total_units", "base_price"];
    const normalized = Object.fromEntries(Object.entries(payload).map(([key, value]) => [key, numericFields.includes(key) ? Number(value) : value]));
    return request<Room>(`${roomServiceURL}/api/v1/properties/${propertyID}/rooms`, { method: "POST", headers: { Authorization: `Bearer ${token}` }, body: JSON.stringify(normalized) });
  },
};
