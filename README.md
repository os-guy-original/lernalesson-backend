# LernaLesson backend

Course format, compiler, and bundle tooling for LernaLesson. The Android app and other clients read the `.lern` content bundles and `.lernpack` audio packs produced here. All outputs are static files, so GitHub Releases, GitHub Pages, or any web host can serve them without a dedicated server.

## Layout

- `cmd/lernactl`: command line tool
- `internal/course`: loads and validates YAML course sources, compiles exercises
- `internal/bundle`: writes deterministic `.lern` content bundles and `.lernpack` audio packs
- `docs/format.md`: source and bundle specification
- `examples/es-from-en`: minimal sample course
- `examples/es-a1`: Spanish A1 course adapted from FreeLingo

## Usage

Requires Go 1.27.4 or newer.

```sh
go build -o lernactl ./cmd/lernactl
./lernactl validate examples/es-from-en
./lernactl build examples/es-from-en -o es-from-en.lern
```

`build` writes the content bundle to the given path and each audio pack to `packs/<pack-id>.lernpack` next to it. Builds are reproducible: the same source produces byte-identical bundles and packs. `build` accepts the output flag before or after the course directory.

## Tests

```sh
go test ./...
```

## License

GNU Affero General Public License v3.0 or later. See `LICENSE`.

The course data in `examples/es-a1` is adapted from FreeLingo under AGPL-3.0-only. See `examples/es-a1/NOTICE.md`.
