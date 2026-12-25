import * as SecureStore from "expo-secure-store";
import { createContext, ReactNode, useContext, useEffect, useState } from "react";

const API = process.env.EXPO_PUBLIC_API_URL;
const KEY = "access_token";

type Auth = {
  token: string | null;
  ready: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (username: string, email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
};

async function post(path: string, body: object) {
  if (!API) throw new Error("EXPO_PUBLIC_API_URL is not set.");
  const res = await fetch(API + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  }).catch((e) => {
    throw new Error(`Can't reach ${API}: ${e.message}`);
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error ?? `Request failed (${res.status}).`);
  return data;
}

const Context = createContext<Auth | null>(null);

function isExpired(token: string) {
  try {
    const payload = token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
    return JSON.parse(atob(payload)).exp * 1000 <= Date.now();
  } catch {
    return true;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    SecureStore.getItemAsync(KEY)
      .then((t) => setToken(t && !isExpired(t) ? t : null))
      .catch(() => {})
      .finally(() => setReady(true));
  }, []);

  async function login(email: string, password: string) {
    const { access_token } = await post("/auth/jwt/create", { email, password });
    await SecureStore.setItemAsync(KEY, access_token);
    setToken(access_token);
  }

  async function register(username: string, email: string, password: string) {
    await post("/api/v1/users", { username, email, password });
    await login(email, password);
  }

  async function logout() {
    await SecureStore.deleteItemAsync(KEY);
    setToken(null);
  }

  return <Context.Provider value={{ token, ready, login, register, logout }}>{children}</Context.Provider>;
}

export function useAuth() {
  const auth = useContext(Context);
  if (!auth) throw new Error("useAuth needs AuthProvider");
  return auth;
}
