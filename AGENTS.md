# Agent Instructions

## Package Manager
- Always use **`bun`** instead of `npm`, `npx`, `yarn`, or `pnpm` for all frontend/JS/TS tasks.
  - Install dependencies: `bun install`
  - Add a package: `bun add <pkg>` / `bun add -d <pkg>`
  - Run scripts: `bun run dev`, `bun run build`, `bun run preview`
  - Run binaries: `bunx <cmd>`
- Do not commit `package-lock.json`, `yarn.lock`, or `pnpm-lock.yaml`.
