"use client";

export function LiveDot({ className = "" }: { className?: string }) {
  return (
    <span
      className={`inline-block w-2 h-2 rounded-full bg-live animate-live-pulse ${className}`}
      aria-label="ao vivo"
    />
  );
}
