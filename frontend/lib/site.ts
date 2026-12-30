const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:6060";

const apiBaseUrl = apiUrl.replace(/\/$/, "");

export const site = {
  name: "Jumpr",
  apiBaseUrl,
  githubUrl: "https://github.com/LupoNetn/jumpr",
  githubAuthUrl: `${apiBaseUrl}/api/v1/auth/github`,
  githubInstallUrl: `${apiBaseUrl}/api/v1/github/install`,
} as const;

export const navItems = [
  { label: "How it works", href: "/#workflow" },
  { label: "Why Jumpr", href: "/#principles" },
  { label: "Your repos", href: "/#access" },
] as const;
