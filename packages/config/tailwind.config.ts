import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "../../packages/ui/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        carbon: "var(--color-carbon)",
        ink:    "var(--color-ink)",
        slate:  "var(--color-slate)",
        signal: "var(--color-signal)",
        live:   "var(--color-live)",
        alert:  "var(--color-alert)",
        gold:   "var(--color-gold)",
        frost:  "var(--color-frost)",
        blue:   "var(--color-blue)",
        purple: "var(--color-purple)",
        orange: "var(--color-orange)",
      },
      fontFamily: { sans: ["var(--font-sans)", "system-ui", "sans-serif"] },
    },
  },
  plugins: [],
};

export default config;
