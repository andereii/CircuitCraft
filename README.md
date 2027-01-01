# CircuitCraft

**English** · [Español](./README.es.md)

CircuitCraft is an educational desktop editor for electrical control circuits on Windows and Linux. It offers a modern alternative to CADe_SIMU, built with Go, Wails 3, Svelte 5, TypeScript and SVG.

**Local simulation.** Start the example, press S1 and release it. KM1 holds the circuit until you press S0. The bilingual library contains 332 entries in 19 groups, including 18 wiring tools. Sheets are temporary. The discrete model supports virtual I/O and does not calculate physical currents or connect to hardware.

[Simulation guide in Spanish](docs/simulacion.md) · [Virtual I/O v1](docs/virtual-io.md) · [Catalog](frontend/src/editor/catalog.json)

## Language and appearance

Switch between English and Spanish in **Edit → Preferences → Language** (**Editar → Preferencias → Idioma**). The app remembers your choice locally. Choose light, dark or system theme. On Windows, you can also use the system accent color. Linux and the browser preview use CircuitCraft blue.

## Build and run

Use the Go version in [go.mod](./go.mod) and Node.js 26. Run the commands from the repository root. Build the frontend first so Go can embed its files.

### Windows x64 · PowerShell

```powershell
npm.cmd --prefix frontend ci
npm.cmd --prefix frontend run build
go build -tags production -ldflags="-H windowsgui" -o bin/CircuitCraft.exe .
.\bin\CircuitCraft.exe
```

### Linux x64 · Ubuntu 24.04

```bash
sudo apt-get update
sudo apt-get install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev
npm --prefix frontend ci
npm --prefix frontend run build
go build -tags production -o bin/CircuitCraft .
./bin/CircuitCraft
```

## Development and tests

After installing dependencies, run `npm --prefix frontend run dev` to preview the UI in a browser. In PowerShell, use `npm.cmd`.

Run the Go checks after building the frontend. Playwright starts its own server on port 5187.

```sh
go test ./...
go vet ./...
node --test .github/changelog.test.mjs
```

**Windows**

```powershell
Push-Location frontend
$env:PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
.\node_modules\.bin\playwright.cmd install chromium --only-shell
.\node_modules\.bin\playwright.cmd test
Pop-Location
```

**Linux**

```bash
(
  cd frontend
  ./node_modules/.bin/playwright install --with-deps chromium --only-shell
  ./node_modules/.bin/playwright test
)
```

## Contributing and CI

Every push and pull request must add a new descriptive bullet of at least three words under `## Sin publicar` in [CHANGELOG.md](./CHANGELOG.md). This applies to documentation, tests and maintenance too. Changing punctuation or reordering existing entries does not count.

CI checks the whole push against the previous branch tip. For new branches it uses the common ancestor with `main`. For pull requests it uses the common ancestor with the target branch. To check your working copy before committing, run the following command in PowerShell or Bash.

```sh
node .github/changelog.mjs $(git rev-parse HEAD)
```

[GitHub Actions](https://github.com/andereii/CircuitCraft/actions/workflows/ci.yml) runs the changelog check before either build. Each platform runs UI tests and Go checks, then uploads its binary as a workflow artifact.

## Roadmap

- Project templates, recent files and recovery.
- Multi-selection and automatic wire routing.
- Symbol details, terminals and available contacts.
- Event history and plant transport adapters.
- Diagnostics linked to components and electrical paths.
- Print preview, scale, title blocks and export.
- Units, accessibility, keyboard shortcuts and guided examples.

[GNU General Public License v3.0](./LICENSE)
