export const workflow = [
  {
    number: "01",
    title: "Pick your repo",
    body: "Connect GitHub and choose the repos Jumpr can see. Everything else on your account stays private.",
    detail: "You choose",
  },
  {
    number: "02",
    title: "Tell Jumpr how to run it",
    body: "Branch, folder, build command, start command. You write it down once and Jumpr follows it every time.",
    detail: "Set it once",
  },
  {
    number: "03",
    title: "Watch it build",
    body: "Every deploy gets its own page and its own logs. If it fails, you can see where, and why.",
    detail: "Logs included",
  },
  {
    number: "04",
    title: "Go live when it works",
    body: "Jumpr checks the new version actually answers before anyone sees it. Broken deploy? The old version keeps serving.",
    detail: "Old one stays up",
  },
] as const;

export const principles = [
  {
    title: "Your repos stay yours",
    body: "Logging in doesn't give Jumpr your code. You connect repos one by one, and Jumpr can only read them. It never writes to your repos.",
  },
  {
    title: "You can see what's happening",
    body: "Queued, building, checking, live, failed. Plain words and real logs, so you always know where a deploy stands.",
  },
  {
    title: "Deploys don't overwrite",
    body: "Every deploy is its own version. If the new one is bad, go back to the one that worked instead of hoping the next push fixes it.",
  },
  {
    title: "Small on purpose",
    body: "Connect a repo, deploy it, read the logs, roll back. That's the whole job right now, and we want it done well before adding more.",
  },
] as const;

export const tickerItems = [
  "your repos, your call",
  "build logs you can read",
  "old version stays up",
  "roll back anytime",
  "read-only access",
  "no fake numbers",
] as const;
