const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:6060";

export const site = {
  name: "Jumpr",
  githubUrl: "https://github.com/LupoNetn/jumpr",
  githubAuthUrl: `${apiUrl.replace(/\/$/, "")}/api/v1/auth/github`,
} as const;

export const navItems = [
  { label: "How it works", href: "/#workflow" },
  { label: "Why Jumpr", href: "/#principles" },
  { label: "Your repos", href: "/#access" },
] as const;
