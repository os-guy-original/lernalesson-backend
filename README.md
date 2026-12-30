# LernaLesson backend

Course format, compiler, and bundle tooling for LernaLesson. The Android app and other clients read the `.lern` bundles produced here. Bundles are static files, so GitHub Releases, GitHub Pages, or any web host can serve them without a dedicated server.

## Layout

- `cmd/lernactl`: command line tool
- `internal/course`: loads and validates YAML course sources, compiles exercises
- `internal/bundle`: writes deterministic `.lern` bundles
- `docs/format.md`: source and bundle specification
- `examples/es-from-en`: sample course

## Usage

Requires Go 1.27.4 or newer.

```sh
go build -o lernactl ./cmd/lernactl
./lernactl validate examples/es-from-en
./lernactl build examples/es-from-en -o es-from-en.lern
```

The build is reproducible: the same source produces byte-identical bundles. `build` accepts the output flag before or after the course directory.

## Tests

```sh
go test ./...
```

## License

GNU Affero General Public License v3.0 or later. See `LICENSE`.
