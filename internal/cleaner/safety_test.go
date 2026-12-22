package cleaner

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestJetBrainsPaths_Windows(t *testing.T) {
	localAppData := t.TempDir()
	jbRoot := filepath.Join(localAppData, "JetBrains")

	mustMkdir := func(parts ...string) string {
		t.Helper()
		p := filepath.Join(parts...)
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatalf("MkdirAll(%q) failed: %v", p, err)
		}
		return p
	}

	ideaCaches := mustMkdir(jbRoot, "IntelliJIdea2024.1", "caches")
	mustMkdir(jbRoot, "IntelliJIdea2024.1", "log")
	mustMkdir(jbRoot, "IntelliJIdea2024.1", "index")
	mustMkdir(jbRoot, "IntelliJIdea2024.1", "LocalHistory")
	pycharmCaches := mustMkdir(jbRoot, "PyCharm2024.2", "caches")
	mustMkdir(jbRoot, "Toolbox", "apps", "Rider")
	mustMkdir(jbRoot, "Toolbox", "caches")
	mustMkdir(jbRoot, "Fleet", "caches")
	mustMkdir(jbRoot, "NoCachesIDE", "log")

	externalDir := t.TempDir()
	symlinkIDE := mustMkdir(jbRoot, "SymlinkIDE")
	if err := os.Symlink(externalDir, filepath.Join(symlinkIDE, "caches")); err != nil {
		t.Fatalf("Symlink failed: %v", err)
	}

	got := jetBrainsPaths("windows", "", localAppData)
	want := []string{ideaCaches, pycharmCaches}
	slices.Sort(got)
	slices.Sort(want)

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("jetBrainsPaths(windows) = %v, want %v", got, want)
	}

	for _, p := range got {
		if p == jbRoot {
			t.Errorf("jetBrainsPaths(windows) must not return JetBrains root %q", jbRoot)
		}
		lower := strings.ToLower(p)
		if strings.Contains(lower, "toolbox") || strings.Contains(lower, "fleet") {
			t.Errorf("jetBrainsPaths(windows) must exclude Toolbox and Fleet, got %q", p)
		}
	}

	// Separate temp dir so case-insensitive filesystems still test lowercase names.
	lowerAppData := t.TempDir()
	mustMkdir(lowerAppData, "JetBrains", "toolbox", "caches")
	mustMkdir(lowerAppData, "JetBrains", "fleet", "caches")
	if gotLower := jetBrainsPaths("windows", "", lowerAppData); len(gotLower) != 0 {
		t.Errorf("jetBrainsPaths(windows) with lowercase toolbox/fleet = %v, want empty", gotLower)
	}

	if gotEmpty := jetBrainsPaths("windows", "", ""); len(gotEmpty) != 0 {
		t.Errorf("jetBrainsPaths(windows, empty) = %v, want empty", gotEmpty)
	}
	if gotMissing := jetBrainsPaths("windows", "", t.TempDir()); len(gotMissing) != 0 {
		t.Errorf("jetBrainsPaths(windows, missing root) = %v, want empty", gotMissing)
	}
}

func TestJetBrainsPaths_DarwinAndLinux(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "dev")

	gotDarwin := jetBrainsPaths("darwin", home, "")
	wantDarwin := []string{filepath.Join(home, "Library", "Caches", "JetBrains")}
	if !reflect.DeepEqual(gotDarwin, wantDarwin) {
		t.Errorf("jetBrainsPaths(darwin) = %v, want %v", gotDarwin, wantDarwin)
	}

	gotLinux := jetBrainsPaths("linux", home, "")
	wantLinux := []string{filepath.Join(home, ".cache", "JetBrains")}
	if !reflect.DeepEqual(gotLinux, wantLinux) {
		t.Errorf("jetBrainsPaths(linux) = %v, want %v", gotLinux, wantLinux)
	}
}

func TestKotlinCleaner_CachePath(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	got, err := (&KotlinCleaner{}).getCachePath()
	if err != nil {
		t.Fatalf("getCachePath() error = %v", err)
	}

	konanRoot := filepath.Join(tmpHome, ".konan")
	want := filepath.Join(konanRoot, "cache")
	if got != want {
		t.Errorf("getCachePath() = %q, want %q", got, want)
	}
	if got == konanRoot {
		t.Errorf("getCachePath() must not return %q directly", konanRoot)
	}

	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}
	if isSafeToDelete(filepath.Join(realHome, ".konan")) {
		t.Errorf("isSafeToDelete must reject ~/.konan")
	}
	if isSafeToDelete(filepath.Join(realHome, ".konan", "kotlin-native-prebuilt")) {
		t.Errorf("isSafeToDelete must reject ~/.konan/kotlin-native-prebuilt")
	}
	if !isSafeToDelete(filepath.Join(realHome, ".konan", "cache")) {
		t.Errorf("isSafeToDelete must allow ~/.konan/cache")
	}
}

func TestConanCleaner_ExcludedAndSafe(t *testing.T) {
	for _, c := range Native() {
		if _, isConan := c.(*ConanCleaner); isConan || strings.EqualFold(c.Name(), "Conan") {
			t.Errorf("Native() must not include ConanCleaner")
		}
	}

	c := &ConanCleaner{}
	if paths := c.getCachePaths(); len(paths) != 0 {
		t.Errorf("ConanCleaner.getCachePaths() = %v, want empty", paths)
	}
	if c.IsInstalled(context.Background()) {
		t.Errorf("ConanCleaner.IsInstalled() = true, want false")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}
	for _, p := range []string{
		filepath.Join(home, ".conan", "data"),
		filepath.Join(home, ".conan2", "p"),
	} {
		if isSafeToDelete(p) {
			t.Errorf("isSafeToDelete(%q) = true, want false", p)
		}
	}
}

func TestUnityCachePaths_ExcludesHubDownloads(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "dev")
	localAppData := filepath.Join(home, "AppData", "Local")
	configDir := filepath.Join(home, ".config")

	tests := []struct {
		name string
		goos string
		want []string
	}{
		{
			name: "darwin",
			goos: "darwin",
			want: []string{
				filepath.Join(home, "Library", "Unity", "cache", "packages"),
				filepath.Join(home, "Library", "Caches", "Unity", "gi_cache"),
			},
		},
		{
			name: "windows",
			goos: "windows",
			want: []string{
				filepath.Join(localAppData, "Unity", "cache", "packages"),
				filepath.Join(localAppData, "Unity", "cache", "gi_cache"),
			},
		},
		{
			name: "linux",
			goos: "linux",
			want: []string{
				filepath.Join(configDir, "unity3d", "cache", "packages"),
				filepath.Join(configDir, "unity3d", "cache", "gi_cache"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unityCachePaths(tt.goos, home, localAppData, configDir)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("unityCachePaths(%s) = %v, want %v", tt.goos, got, tt.want)
			}
			for _, p := range got {
				lower := strings.ToLower(p)
				if strings.Contains(lower, "unityhub") || strings.Contains(lower, "downloads") {
					t.Errorf("unityCachePaths(%s) must exclude UnityHub/Downloads, got %q", tt.goos, p)
				}
			}
		})
	}

	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}
	if isSafeToDelete(filepath.Join(realHome, "Library", "Application Support", "UnityHub", "Downloads")) {
		t.Errorf("isSafeToDelete must reject UnityHub/Downloads")
	}
}

func TestCargoCleaner_ExcludesGit(t *testing.T) {
	cargoHome := t.TempDir()
	t.Setenv("CARGO_HOME", cargoHome)

	got, err := (&CargoCleaner{}).getCachePaths()
	if err != nil {
		t.Fatalf("getCachePaths() error = %v", err)
	}

	want := []string{
		filepath.Join(cargoHome, "registry", "cache"),
		filepath.Join(cargoHome, "registry", "src"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CargoCleaner.getCachePaths() = %v, want %v", got, want)
	}

	gitPath := filepath.Join(cargoHome, "git")
	for _, p := range got {
		if p == gitPath || strings.HasPrefix(p, gitPath+string(filepath.Separator)) {
			t.Errorf("CargoCleaner.getCachePaths() must exclude .cargo/git, got %q", p)
		}
	}

	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}
	if isSafeToDelete(filepath.Join(realHome, ".cargo", "git")) {
		t.Errorf("isSafeToDelete must reject ~/.cargo/git")
	}
	if isSafeToDelete(filepath.Join(realHome, ".cargo", "bin")) {
		t.Errorf("isSafeToDelete must reject ~/.cargo/bin")
	}
	if !isSafeToDelete(filepath.Join(realHome, ".cargo", "registry", "cache")) {
		t.Errorf("isSafeToDelete must allow ~/.cargo/registry/cache")
	}
	if !isSafeToDelete(filepath.Join(realHome, ".cargo", "registry", "src")) {
		t.Errorf("isSafeToDelete must allow ~/.cargo/registry/src")
	}
}

func TestParseDotnetCachePaths_ExcludesGlobalPackages(t *testing.T) {
	output := strings.Join([]string{
		"http-cache: /Users/dev/.local/share/NuGet/http-cache\r",
		"global-packages: /Users/dev/.nuget/packages\r",
		"temp: /tmp/NuGetScratch\r",
		"info : plugins-cache: /Users/dev/.local/share/NuGet/plugin-cache",
		"global-packages: /Users/dev/temp:notacache/packages",
	}, "\n")

	got := parseDotnetCachePaths(output)
	want := []string{
		"/Users/dev/.local/share/NuGet/http-cache",
		"/tmp/NuGetScratch",
		"/Users/dev/.local/share/NuGet/plugin-cache",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseDotnetCachePaths() = %v, want %v", got, want)
	}

	for _, cache := range dotnetDisposableCaches {
		if cache == "global-packages" || cache == "all" {
			t.Errorf("dotnetDisposableCaches must not include %q", cache)
		}
	}
}

func TestGoCleaner_OnlyTargetsGoCache(t *testing.T) {
	wantEnv := []string{"GOCACHE"}
	if gotEnv := goCacheEnvVars(); !reflect.DeepEqual(gotEnv, wantEnv) {
		t.Fatalf("goCacheEnvVars() = %v, want %v", gotEnv, wantEnv)
	}

	wantArgs := []string{"clean", "-cache"}
	if gotArgs := goCleanArgs(); !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("goCleanArgs() = %v, want %v", gotArgs, wantArgs)
	}

	goCache := t.TempDir()
	goModCache := t.TempDir()
	t.Setenv("GOCACHE", goCache)
	t.Setenv("GOMODCACHE", goModCache)

	got, err := (&GoCleaner{}).getCachePaths(context.Background())
	if err != nil {
		t.Fatalf("GoCleaner.getCachePaths() error = %v", err)
	}
	if !reflect.DeepEqual(got, []string{goCache}) {
		t.Fatalf("GoCleaner.getCachePaths() = %v, want [%q]", got, goCache)
	}
}
