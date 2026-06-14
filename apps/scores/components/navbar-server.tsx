import { fetchCompetitions } from "@/lib/api";
import { Navbar } from "./navbar";

export async function NavbarServer() {
  const competitions = await fetchCompetitions();
  return <Navbar competitions={competitions} />;
}
