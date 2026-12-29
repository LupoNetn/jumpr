export const workflow = [
  {
    number: "01",
    title: "Select the repository",
    body: "Install Jumpr only where it belongs. Repository access stays scoped to the projects you choose, not everything you own.",
    detail: "Selected access",
  },
  {
    number: "02",
    title: "Describe the service",
    body: "Branch, root directory, build command, start command, and health path become one explicit deployment contract.",
    detail: "No hidden defaults",
  },
  {
    number: "03",
    title: "Build in the open",
    body: "Each attempt gets its own record and log stream, so a failed release explains itself instead of disappearing into a spinner.",
    detail: "Visible state",
  },
  {
    number: "04",
    title: "Route when healthy",
    body: "Traffic moves only after the new version proves it can answer. The previous release remains the fallback, not a memory.",
    detail: "Health before traffic",
  },
] as const;

export const principles = [
  {
    title: "Permission with edges",
    body: "Login proves identity. Repository access is a separate installation, limited to selected repos and read-only contents.",
  },
  {
    title: "State you can inspect",
    body: "Queued, building, checking, live, failed. Deployment should read like a system, not a slot machine.",
  },
  {
    title: "Releases, not overwrites",
    body: "A deploy is a new version with a history. Rollback means choosing a known release again, not rebuilding from hope.",
  },
  {
    title: "Small surface, sharp tools",
    body: "Jumpr is being built around the core path first: connect, configure, deploy, observe, recover.",
  },
] as const;

export const tickerItems = [
  "selected repositories",
  "explicit build contracts",
  "health-gated routing",
  "deployment logs",
  "reversible releases",
  "read-only repo access",
] as const;
