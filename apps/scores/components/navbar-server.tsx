import { connection } from "next/server";
import { fetchCompetitions } from "@/lib/api";
import { Navbar } from "./navbar";

export async function NavbarServer() {
  await connection();
  const competitions = await fetchCompetitions();
  return <Navbar competitions={competitions} />;
}
