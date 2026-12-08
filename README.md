<h1 align="center">pig-rex</h1>

<p align="center">
  Go extension and fused PiG Piglet for the Rex terminal multiplexer.
</p>

<p align="center">
  <a href="https://github.com/Pi-in-Go/pig-rex/actions/workflows/ci.yml"><img src="https://github.com/Pi-in-Go/pig-rex/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8" alt="Go: 1.26+">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue" alt="License: MIT"></a>
  <br>
  <a href="https://www.superlogical.com/rex/docs"><img src="https://img.shields.io/badge/Rex-superlogical.com/rex-8A2BE2" alt="Rex: superlogical.com/rex"></a>
  <a href="https://pi-in-go.dev"><img src="https://img.shields.io/badge/PiG-pi--in--go.dev-25c99b" alt="PiG: pi-in-go.dev"></a>
</p>

---

`pig-rex` provides a standalone [PiG](https://github.com/MichaelKinsy/PiG) package and optional fused Piglet binary for integrating with the [Rex](https://www.superlogical.com/rex/docs) terminal multiplexer. It stays inert unless `REX_BLOCK` is set and `rex` is on `PATH`.

## Install or build

Requires Go 1.26+ and a matching `pig` binary.

Install the standalone package in plain PiG:

```sh
pig package validate ./components/rex
pig install ./components/rex
```

Or build the fused Piglet binary:

```sh
mkdir -p dist/staged/piglets/pig-rex/packages
cp -R piglets/pig-rex/. dist/staged/piglets/pig-rex/
cp -R components/rex dist/staged/piglets/pig-rex/packages/rex
sed 's|local:\.\./\.\./components/rex|local:./packages/rex|g' \
  piglets/pig-rex/piglet.yaml > dist/staged/piglets/pig-rex/piglet.yaml

pig piglet validate dist/staged/piglets/pig-rex/piglet.yaml
pig piglet build dist/staged/piglets/pig-rex/piglet.yaml --format binary --out ./pig-rex
```

## Layout

```text
components/rex/   Standalone PiG package (Go extension + pigpen-rex skill)
piglets/pig-rex/  Optional fused Piglet manifest, frontend, PARITY.md, proof/
```

## Test

```sh
go -C components/rex/extensions/rex test -count=1 ./...
go -C piglets/pig-rex/frontend test -count=1 ./...
```

## License

Licensed under [MIT](LICENSE). See [`components/rex/provenance.json`](components/rex/provenance.json).
