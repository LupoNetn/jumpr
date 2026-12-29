# Jumpr frontend

Next.js frontend for Jumpr, a deployment platform for web services from selected GitHub repositories.

## Run locally

```bash
npm install
cp .env.example .env.local
npm run dev
```

Open [http://localhost:3000](http://localhost:3000).

The GitHub login button points to:

```text
${NEXT_PUBLIC_API_URL}/api/v1/auth/github
```

For local development, run the Jumpr backend on port `6060` and set its
`FRONTEND_URL` to `http://localhost:3000`.

## Checks

```bash
npm run lint
npx tsc --noEmit
npm run build
```
