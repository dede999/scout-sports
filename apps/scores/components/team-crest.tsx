"use client";

import { useState } from "react";
import type { Team } from "@scout/shared/types";

type TeamCrestProps = {
  team?: Team;
  size?: "sm" | "md";
};

const SIZE = { sm: "w-5 h-5 text-[8px]", md: "w-7 h-7 text-[9px]" } as const;

export function TeamCrest({ team, size = "md" }: TeamCrestProps) {
  const [imgError, setImgError] = useState(false);
  const dim = SIZE[size];

  if (!team) {
    return <div className={`${dim} rounded-full bg-slate shrink-0`} />;
  }

  const abbr = team.abbr?.trim().slice(0, 3) ?? "?";
  const bg = team.colors?.primary ?? "#1C2730";

  if (!team.crest_url || imgError) {
    return (
      <div
        className={`${dim} rounded-full flex items-center justify-center font-bold text-white shrink-0`}
        style={{ backgroundColor: bg }}
      >
        {abbr}
      </div>
    );
  }

  return (
    <img
      src={team.crest_url}
      alt={team.name}
      className={`${dim} object-contain shrink-0`}
      onError={() => setImgError(true)}
    />
  );
}
