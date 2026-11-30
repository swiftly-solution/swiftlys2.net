# swiftlys2.net

| Folder   | What |
| -------- | ---- |
| `server` | Go server on [minato](https://github.com/swiftly-headquarters/minato), set up from the [Kura](https://github.com/swiftly-headquarters/kura) `web` template. One binary serves REST, gRPC and gRPC-web on one port, the MCP server, `llms.txt`, and the built web app. |
| `web`    | React app built with Vite and React Router. It calls the server through the gRPC-web client in `web/src/lib/sdk`, generated from `server/api.proto`. |

The server reads the game dumps from [Swiftly-Tracker/CS2-Dumps](https://github.com/Swiftly-Tracker/CS2-Dumps) and the docs from [swiftlys2.net-docs](https://github.com/swiftly-solution/swiftlys2.net-docs), and keeps them in memory, reloading when their latest commit changes.

## Routes

Every `/api/*` route of the old Next.js app keeps its path and query parameters and is also a gRPC method of `swiftlys2.v1.App` (contract at `/api.proto`, OpenAPI at `/openapi.json`). What changed for REST callers:

- Lists come wrapped in an object: `{versions}`, `{results}`, `{names}`, `{modules}`, `{files}`, `{languages}`, `{releases}`, `{contributors}`, `{release}`.
- `/api/*/modules` and `/api/*/list` return one JSON object instead of NDJSON.
- Nullable fields are left out instead of `null`.

These stay plain HTTP: `/api/mcp` (MCP, Streamable HTTP), `/api/search/export` (NDJSON for Typesense), `/llms.txt`, `/llms-full.txt`.

Docs pages are sent as MDX (`/api/docs/page`) and compiled in the browser.

## Environment

| Variable | Meaning |
| -------- | ------- |
| `GITHUB_TOKEN` | Optional. Raises the GitHub API rate limit used for commit checks, version history, releases and the protobuf file list. |
| `PORT` | Listen port, default 8080 |

## Development

```bash
kura dev                         # Vite and the server together; open http://localhost:8080
```

Without Kura: `pnpm dev` in `web` and `go run . -dev` in `server`. After changing routes in `server/`, regenerate the contract and the client and commit both (`kura dev` does this on save):

```bash
cd web && pnpm sdk               # writes server/api.proto and web/src/lib/sdk
cd server && go test ./...
```

API types get unique, domain-prefixed names (`SchemaModule`, `ConvarModule`): minato names proto messages after Go types, and gives a second type with the same name a numeric suffix. Use `int32` or `float64` for numbers, since 64-bit integers become `bigint` in the TypeScript client.

## Production

```bash
cd web && pnpm build             # into server/dist/web, embedded in the binary
go build -o out ./server         # one binary
```

`railpack.json` does the same in [Railpack](https://railpack.com); `kura build` runs it.
