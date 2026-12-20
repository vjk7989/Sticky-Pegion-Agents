# Agents for Sticky Pigeon

AI agents that act on your behalf through tools and MCP servers, with a built-in MCP server for external AI clients.

This is the Sticky Pigeon fork of [mattermost-plugin-agents](https://github.com/mattermost/mattermost-plugin-agents) v2.16.0 (Apache-2.0). Fork repository: https://github.com/vjk7989/Sticky-Pegion-Agents

## What differs from upstream

- **Licence checks are replaced.** The `enterprise/` directory is our own Apache-2.0 code. It contains no Source Available code from upstream.
- **Plugin id stays `mattermost-ai`.** The core server, desktop app and mobile apps hard-code this id, so changing it would break them.
- **No default AI service.** Nothing is configured out of the box. A system admin adds an AI service before any agent can answer.

## Build

```sh
make dist
```

The plugin bundle is written to `dist/`. Run `make help` to list other targets (`make check`, `make test`).

## License

Licensed under [Apache-2.0](./LICENSE.txt). Upstream attribution is kept in [NOTICE.txt](./NOTICE.txt).
