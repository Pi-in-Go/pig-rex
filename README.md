# pig-rex

Go extension and fused [PiG](https://github.com/MichaelKinsy/PiG) (`v0.9.0`) Piglet for the [Rex](https://www.superlogical.com/rex/docs) terminal multiplexer.

## What It Ships

- **`components/rex`**: Standalone PiG Package with the `rex` Go extension (`extensions/rex`) and the `pigpen-rex` Skill (`skills/pigpen-rex/SKILL.md`). Completely inert unless `REX_BLOCK` is set and `rex` is on `PATH`.
- **`piglets/pig-rex`**: Optional fused Piglet manifest (`piglet.yaml`) that composes `components/rex` with PiG.

## Build and Run

Requires PiG `v0.9.0` (`pig`) and Go `1.26+`.

Install the standalone Package in plain PiG:

```bash
pig package validate ./components/rex
pig install ./components/rex
```

Or build the fused Piglet binary:

```bash
mkdir -p dist/staged/piglets/pig-rex/packages
cp -R piglets/pig-rex/. dist/staged/piglets/pig-rex/
cp -R components/rex dist/staged/piglets/pig-rex/packages/rex
sed 's|local:\.\./\.\./components/rex|local:./packages/rex|g' \
  piglets/pig-rex/piglet.yaml > dist/staged/piglets/pig-rex/piglet.yaml

pig piglet validate dist/staged/piglets/pig-rex/piglet.yaml
pig piglet build dist/staged/piglets/pig-rex/piglet.yaml --format binary --out ./pig-rex
```

## Development and Verification

```bash
# Run Go unit tests (with a local PiG v0.9.0 SDK checkout via go.work)
go -C components/rex/extensions/rex test -count=1 -race ./...
```

## License

Licensed under the [MIT License](LICENSE).
