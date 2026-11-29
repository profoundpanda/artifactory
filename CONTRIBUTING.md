# Contributing

Thanks for helping. A few things make reviews quick:

- Open an issue before large changes so the design can be agreed first. `PLAN.md` is the source of truth for behaviour.
- Follow the conventions in `AGENTS.md`: dependencies point inward, permissions are decided only in the service layer, and new extension points are interfaces plus registries.
- Add tests with behaviour changes. `make test` and `make lint` must pass.
- Keep pull requests focused, one concern each.

## Local development

```sh
make web           # once, and after changing web/
make dev           # http://localhost:8080, with "Sign in (development)" enabled
cd web && npm run dev   # optional: hot-reloading dashboard on :5173, proxying the API
```

Artifacts are served at `http://<slug>.localhost:8080`, which modern browsers resolve to your machine.

By contributing you agree that your contributions are licensed under the Apache License 2.0.
