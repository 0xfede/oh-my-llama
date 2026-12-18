# AGENTS.md

## Oh My Llama

This checkout contains Oh My Llama, the macOS soft fork of Ollama at
`0xfede/oh-my-llama`. Read [.github/README.md](.github/README.md) for fork
features, build commands, and the update channel. The root README and
`docs/development.md` describe upstream Ollama.

- `origin` is the fork and `upstream` is `ollama/ollama`. The sync workflow
  rebases `origin/main` onto upstream release tags. Check its current commit
  and `UPSTREAM_VERSION` before starting. If the local branch has diverged,
  preserve it and create a feature branch from the current fork base.
- Keep fork changes small and replayable. Use idempotent fork database
  migrations after the upstream migrations, following
  `app/store/keepalive_omll.go`. Use `/api/show` for model capabilities.
- Test desktop changes with `go test ./app/store ./app/ui` and
  `npm --prefix app/ui/app test -- --run`. Run `go generate ./app/ui` when
  changing the Go types consumed by the React app.
- The sync workflow triggers the release workflow with an `omll-v*` tag.
  Published releases also carry the macOS update feed. A feature branch can
  be built and tested locally without touching that feed.

## Building

For a full build from the repository root:

```sh
cmake -B build .
cmake --build build --parallel 8
./ollama serve
```

For quick Go-only iteration against an existing native payload:

```sh
go build .
go run . serve
```

See `docs/development.md` for prerequisites, platform notes, GPU backends, and
the full development workflow.
