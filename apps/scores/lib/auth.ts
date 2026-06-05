import { cookies } from "next/headers";
import type { User } from "@scout/shared/types";

// Lê o usuário autenticado a partir do cookie HttpOnly.
// Retorna null para usuários anônimos — nunca lança exceção.
export async function getUser(): Promise<User | null> {
  const cookieStore = await cookies();
  const token = cookieStore.get("scout_token")?.value;
  if (!token) return null;

  try {
    const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/v1/auth/me`, {
      headers: { Authorization: `Bearer ${token}` },
      next: { revalidate: 60 },
    });
    if (!res.ok) return null;
    return res.json();
  } catch {
    return null;
  }
}
