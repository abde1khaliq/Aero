const API = process.env.EXPO_PUBLIC_API_URL ?? "";

export type ImageItem = {
  id: number;
  image_url: string;
};

export class ApiError extends Error {
  status: number;

  constructor(message: string, status = 0) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export async function fetchUserImages(token: string, signal?: AbortSignal): Promise<ImageItem[]> {
  if (!API) {
    throw new ApiError("EXPO_PUBLIC_API_URL is not set.");
  }

  let res: Response;
  try {
    res = await fetch(`${API}/api/v1/images`, {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
        Accept: "application/json",
      },
      signal,
    });
  } catch (e) {
    if (e instanceof Error && e.name === "AbortError") throw e;
    const message = e instanceof Error ? e.message : "Network error";
    throw new ApiError(`Couldn't connect to server: ${message}`);
  }

  const data = await res.json().catch(() => null);
  if (!res.ok) {
    if (res.status === 401) {
      throw new ApiError("Your session has expired. Please sign in again.", 401);
    }
    const serverMessage =
      data && typeof data === "object" && "error" in data && typeof data.error === "string"
        ? data.error
        : `Failed to load photos (${res.status}).`;
    throw new ApiError(serverMessage, res.status);
  }

  return Array.isArray(data) ? data : [];
}

export function getImageSource(imageUrl: string, token: string) {
  const uri = imageUrl.startsWith("http") ? imageUrl : `${API}${imageUrl}`;
  return {
    uri,
    headers: {
      Authorization: `Bearer ${token}`,
    },
  };
}

export function getUserEmailFromToken(token: string | null): string | null {
  if (!token) return null;
  try {
    const part = token.split(".")[1];
    if (!part) return null;
    const payload = part.replace(/-/g, "+").replace(/_/g, "/");
    const parsed = JSON.parse(atob(payload));
    return typeof parsed.email === "string" ? parsed.email : null;
  } catch {
    return null;
  }
}
