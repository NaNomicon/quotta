# quotta

`quotta` is a small Go CLI for checking quota usage across providers.

## Quick start

```bash
cp quotta.example.toml quotta.toml
go run ./src/cmd/quotta
```

Watch mode:

```bash
go run ./src/cmd/quotta -w
```

## Install from source

```bash
go build -o quotta ./src/cmd/quotta
./quotta
```

## Homebrew

After release publication, install with:

```bash
brew tap NaNomicon/homebrew-tap
brew install quotta
```

## Releases

Release Please opens and updates release PRs from `main`. When a release is published, GitHub Actions builds release tarballs for macOS and Linux, uploads them to the GitHub release, and opens a PR against `NaNomicon/homebrew-tap` to update `Formula/quotta.rb` with the new version and source tarball SHA.
