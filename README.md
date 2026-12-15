# Laravel Go + Inertia + MyGo

A desktop starter with one React welcome page. [Laravel Go](https://laravel.com/go/docs) handles both full-page and [Inertia](https://inertiajs.com/) visits. [Laravel MyGo](https://github.com/Noah-Wilderom/laravel-mygo) connects the Laravel handler to MyGo's private webview protocol. The desktop app opens **no listening socket** and needs neither Node nor a separate web server at runtime.

## Run

Install Go 1.27.5+, Node.js 26 with npm, and the system webview. Linux needs a graphical session, GTK 4.14+ and WebKitGTK 6 (`sudo apt install libwebkitgtk-6.0-4` on Ubuntu 24.04). macOS uses WKWebView; Windows uses the WebView2 runtime.

```sh
npm ci --ignore-scripts
npm run build
go run .
```

Build the frontend **before any Go command that compiles the app**. esbuild bundles the TypeScript, CSS and SVG into `resources/build/`. Go embeds the two bundles and the HTML view. After a frontend edit, repeat `npm run build` and restart the app. To produce a standalone executable, run `go build -o app .` (`app.exe` on Windows).

Click the logo to make an Inertia visit to `/` without a full reload. The resource links open outside the desktop window. Set `APP_NAME` to change the window title and heading. The desktop process reads configuration from the environment and an optional `.env` in `LaravelMyGoInertia` under the OS user config directory.

## Extend the starter

- `main.go` launches `desktop.RunWebView` with no arguments. With arguments it runs the regular Laravel CLI in the project directory, e.g. `go run . route:list` or `go run . list`.
- `bootstrap/app.go` and `routes/web.go` register a stateless GET route with Laravel's Inertia middleware and mount embedded assets under `/vendor/app/`. No database or app key is needed. Use Laravel's web middleware group and configure a key and session storage before adding session-backed forms or authentication.
- `handlers/welcome/show.go` renders `Welcome` with the application name and framework versions. Register new React components in `resources/js/app.tsx` alongside `resources/js/pages/Welcome.tsx`.
- Change the example identifier in `mygo.json` before packaging your own app.

## Live events and distribution

Use `desktop.Forward` to send explicitly selected Laravel events to React. Subscribe with `window.mygo.on` in an effect and dispose the subscription on unmount. The [live update guide](https://github.com/Noah-Wilderom/laravel-mygo/blob/master/docs/updates.md) explains transaction boundaries and which data is safe to broadcast.

Run `npm run build` followed by `go tool mygo build` to create a desktop package under `dist/`. Change the identifier, name, slug, version and data directory for your app. The updater stays disabled until you configure your own public key and release feed in `mygo.json`. Follow the [signed release guide](https://github.com/Noah-Wilderom/laravel-mygo/blob/master/docs/updates.md#signed-releases-come-from-mygo). Never commit a private key.

## Check

After building the frontend:

```sh
npm run lint
npm run types:check
go vet ./...
go test -race ./...
npm audit
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

The feature test checks initial HTML, both bundles and the `X-Inertia` response. Run `go test -tags webview -count=1 .` in a graphical session to launch the real MyGo window, wait for React to render and verify the logo click returns a successful Inertia visit with matching props. On headless Linux with Xvfb and xauth installed:

```sh
WEBKIT_DISABLE_DMABUF_RENDERER=1 xvfb-run -a go test -tags webview -count=1 -timeout 60s .
```
