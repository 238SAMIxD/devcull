# devcull 🧹

> A lightning-fast, extensible CLI to reclaim gigabytes of stale developer caches.

`devcull` safely hunts down and removes massive, forgotten cache directories left behind by IDEs, package managers, and toolchains. It features a concurrent Go execution engine and a language-agnostic plugin system, allowing anyone to extend it.

## Features

- **Blazing Fast:** Concurrent engine scans your entire filesystem in milliseconds.
- **Safe by Default:** Strictly targets disposable caches (indexes, derived data, cached packages). Never touches user settings or source code.
- **Extensible Architecture:** Write custom cleaners in _any_ language (TypeScript, Bash, Python, Go) using standard subprocesses and JSON.
- **Dry-Run Mode:** See exactly what will be deleted and how much space you will save before touching the disk.

## Installation

**Requires Go 1.27.1+**

```bash
go install github.com/238SAMIxD/devcull/cmd/devcull@latest
```

_(Note: Pre-compiled binaries for Mac, Linux, and Windows are coming in the official v0.1.0 release!)_

## Usage

**1. Scan for reclaimable space**
Find out exactly how much disk space is being wasted by stale caches.

```bash
devcull scan
```

**2. Clean caches**
Reclaim the space. (You can also run `devcull clean --dry-run` to test the waters).

```bash
devcull clean
```

## Supported Targets (Native)

- **Apple Ecosystem:** Xcode (DerivedData), SwiftPM, iOS Simulator Caches
- **Java:** Android Studio, Maven, Gradle, Kotlin
- **Node & JS:** npm, pnpm, yarn, bun, deno caches
- **IDEs & Editors:** VS Code, JetBrains (IntelliJ, WebStorm, etc.), Neovim, Visual Studio, Eclipse, Sublime Text

> **Safety notes:** `devcull clean` strictly targets disposable caches by default and preserves installed apps, toolchains, installers, and package stores:
> - **Conan** is intentionally excluded from default `devcull clean` because `~/.conan/data` (Conan 1) and `~/.conan2/p` (Conan 2) hold full package stores (exported recipes, locally built/private packages, and Conan 2's SQLite index) rather than disposable download caches. Use `conan cache clean` or `conan remove` directly, or manage a configured `download_cache`.
> - **JetBrains (Windows)** only cleans `<Product>\caches` directories under `%LOCALAPPDATA%\JetBrains` (excluding `Toolbox` and `Fleet`).
> - **Kotlin** only cleans `~/.konan/cache` (preserving Kotlin/Native toolchains in `~/.konan`).
> - **Unity** excludes `UnityHub/Downloads` editor installers across all platforms.
> - **Cargo**, **.NET**, and **Go** preserve offline package stores by default: Cargo excludes `~/.cargo/git`, `dotnet` clears `http-cache`, `temp`, and `plugins-cache` (excluding `global-packages`), and Go runs `go clean -cache` only (excluding `GOMODCACHE`).

## The Plugin Ecosystem

`devcull` doesn't just rely on native Go implementations. You can drop a custom plugin into `~/.config/devcull/plugins/` written in **any language**. The engine communicates with plugins by passing commands as positional CLI arguments (e.g., `./plugin clean`) and expects a single JSON response on standard output.

Want to build a plugin to clear out Chrome's cache in TypeScript, or a Docker cleanup script in Bash? Check out [Contributing Guide](CONTRIBUTING.md).

## 🤝 A Note on AI & Contributions

I'm currently exploring Go to build high-performance CLI tools, and `devcull` was largely architected and built with the help of AI coding assistants. 

While the core engine has undergone strict human code reviews and security audits to ensure your paths, environments, and data remain completely safe, the codebase itself might not perfectly align with idiomatic Go standards just yet. 

**I'm actively looking for experienced Go developers to help with:**
* Reviewing and optimizing the concurrent engine.
* Auditing the cross-platform filesystem logic.
* Steering the architecture for the upcoming v1.0 release.

If you're a Go veteran (or just someone who is passionate about reclaiming disk space from runaway caches), your PRs, code reviews, and architectural roasts are highly welcome! Check out the [Contributing Guide](CONTRIBUTING.md) to jump in.
