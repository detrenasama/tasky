package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/detrenasama/tasky/indicators/noctalia"
)

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.1.0", "v0.2.0", -1},
		{"v1.2.3", "v1.2.3", 0},
		{"0.10.0", "0.9.9", 1},
		{"v2.0.0", "v1.9.9", 1},
		{"1.2", "1.2.0", 0},
		{"dev", "dev", 0},
		{"v0.1.10", "v0.1.2", 1},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestIsRelease(t *testing.T) {
	cases := []struct {
		v  string
		ok bool
	}{
		{"v0.5.4", true},
		{"0.5.4", true},
		{" v1.2.3 ", true},
		{"v0.5", false},
		{"v0.5.4.1", false},
		{"dev", false},
		{"v0.5.4-3-gabc123", false},
		{"v0.5.4-dirty", false},
		{"", false},
	}
	for _, c := range cases {
		if got := IsRelease(c.v); got != c.ok {
			t.Errorf("IsRelease(%q) = %v, want %v", c.v, got, c.ok)
		}
	}
}

func TestCanonical(t *testing.T) {
	cases := []struct{ in, want string }{
		{"v0.5.4", "v0.5.4"},
		{"0.5.4", "v0.5.4"},
		{" v1.2.3 ", "v1.2.3"},
		{"dev", ""},
		{"v0.5.4-1-gabc", ""},
	}
	for _, c := range cases {
		if got := Canonical(c.in); got != c.want {
			t.Errorf("Canonical(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func makeTar(t *testing.T, binData []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "tasky", Mode: 0o755, Size: int64(len(binData))}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(binData); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// makeTarMulti строит tar.gz из нескольких файлов (имя -> содержимое).
func makeTarMulti(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, data := range files {
		hdr := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(data))}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestUpdateNoctaliaPlugin проверяет, что обновление перезаписывает файлы
// уже установленного плагина из встроенных копий и не трогает отсутствующий.
func TestUpdateNoctaliaPlugin(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	dir := noctaliaPluginDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "widget.luau")
	if err := os.WriteFile(stale, []byte("OLD"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateNoctaliaPlugin(); err != nil {
		t.Fatalf("updateNoctaliaPlugin: %v", err)
	}
	for _, name := range []string{"plugin.toml", "widget.luau", "service.luau", "panel.luau", "common.luau"} {
		want, err := noctalia.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s не записан: %v", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s = %q, want встроенную копию", name, got)
		}
	}

	// Нет каталога плагина — обновление должно быть no-op.
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "empty"))
	if err := updateNoctaliaPlugin(); err != nil {
		t.Fatalf("updateNoctaliaPlugin без плагина: %v", err)
	}
}

func TestExtractFile(t *testing.T) {
	tarBytes := makeTarMulti(t, map[string][]byte{
		"tasky":               []byte("MAINBIN"),
		"tasky-indicator.exe": []byte("INDBIN"),
		"readme.txt":          []byte("ignore"),
	})
	tmp := t.TempDir()
	tarPath := filepath.Join(tmp, "a.tar.gz")
	if err := os.WriteFile(tarPath, tarBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	// Извлечение конкретного файла по имени.
	got := filepath.Join(tmp, "out")
	if err := extractFile(tarPath, "tasky-indicator.exe", got); err != nil {
		t.Fatalf("extractFile: %v", err)
	}
	if data, err := os.ReadFile(got); err != nil || string(data) != "INDBIN" {
		t.Fatalf("извлечённое содержимое = %q, %v", data, err)
	}

	// extractTar выбирает tasky (на Windows — tasky.exe).
	mainOut := filepath.Join(tmp, "main")
	if err := extractTar(tarPath, mainOut); err != nil {
		t.Fatalf("extractTar: %v", err)
	}
	if data, err := os.ReadFile(mainOut); err != nil || string(data) != "MAINBIN" {
		t.Fatalf("extractTar содержимое = %q, %v", data, err)
	}

	// Отсутствующий файл — ошибка.
	if err := extractFile(tarPath, "nope", filepath.Join(tmp, "x")); err == nil {
		t.Fatalf("ожидалась ошибка для отсутствующего файла")
	}
}

// TestExtractFileDotPrefix проверяет, что имена с префиксом "./" (как их
// сохраняет `tar czf … .`) корректно находятся extractFile/extractTar.
// Регрессия: раньше сравнивалось точное имя hdr.Name == name, и "./tasky"
// не совпадал с "tasky" → «в архиве нет файла tasky».
func TestExtractFileDotPrefix(t *testing.T) {
	tarBytes := makeTarMulti(t, map[string][]byte{
		"./tasky":               []byte("MAINBIN"),
		"./tasky-indicator.exe": []byte("INDBIN"),
	})
	tmp := t.TempDir()
	tarPath := filepath.Join(tmp, "a.tar.gz")
	if err := os.WriteFile(tarPath, tarBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	got := filepath.Join(tmp, "out")
	if err := extractFile(tarPath, "tasky", got); err != nil {
		t.Fatalf("extractFile(./tasky): %v", err)
	}
	if data, err := os.ReadFile(got); err != nil || string(data) != "MAINBIN" {
		t.Fatalf("содержимое = %q, %v", data, err)
	}

	if err := extractFile(tarPath, "tasky-indicator.exe", filepath.Join(tmp, "ind")); err != nil {
		t.Fatalf("extractFile(./tasky-indicator.exe): %v", err)
	}

	mainOut := filepath.Join(tmp, "main")
	if err := extractTar(tarPath, mainOut); err != nil {
		t.Fatalf("extractTar: %v", err)
	}
	if data, err := os.ReadFile(mainOut); err != nil || string(data) != "MAINBIN" {
		t.Fatalf("extractTar содержимое = %q, %v", data, err)
	}
}

// fakeServer поднимает httptest-сервер, эмулирующий GitHub Releases: latest,
// бинарник и SHA256SUMS.
func fakeServer(t *testing.T, tag string, binData []byte, badSum bool) *httptest.Server {
	t.Helper()
	tarBytes := makeTar(t, binData)
	good := sum(tarBytes)
	want := good
	if badSum {
		want = strings.Repeat("0", 64)
	}
	mux := http.NewServeMux()
	base := "http://"
	mux.HandleFunc("/repos/"+Repo+"/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		u := base + r.Host
		fmt.Fprintf(w, `{"tag_name":%q,"assets":[`+
			`{"name":%q,"browser_download_url":%q},`+
			`{"name":"SHA256SUMS","browser_download_url":%q}]}`,
			tag, assetName(), u+"/bin", u+"/sums")
	})
	mux.HandleFunc("/bin", func(w http.ResponseWriter, r *http.Request) {
		w.Write(tarBytes)
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", want, assetName())
	})
	srv := httptest.NewServer(mux)
	apiBase = srv.URL
	t.Cleanup(func() {
		srv.Close()
		apiBase = "https://api.github.com"
	})
	return srv
}

func TestUpgradeTo(t *testing.T) {
	binData := []byte("#!/bin/sh\necho fake tasky\n")

	t.Run("новая версия", func(t *testing.T) {
		fakeServer(t, "v2.0.0", binData, false)
		exe := filepath.Join(t.TempDir(), "tasky")
		if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
			t.Fatal(err)
		}
		next, replaced, err := upgradeTo("v1.0.0", exe, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !replaced || next != "v2.0.0" {
			t.Fatalf("replaced=%v next=%q", replaced, next)
		}
		got, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, binData) {
			t.Errorf("бинарник не заменён: %q", got)
		}
		st, _ := os.Stat(exe)
		if st.Mode()&0o111 == 0 {
			t.Error("бинарник не исполняемый")
		}
	})

	t.Run("версия актуальна", func(t *testing.T) {
		fakeServer(t, "v1.0.0", binData, false)
		exe := filepath.Join(t.TempDir(), "tasky")
		os.WriteFile(exe, []byte("old"), 0o755)
		next, replaced, err := upgradeTo("v1.0.0", exe, nil)
		if err != nil {
			t.Fatal(err)
		}
		if replaced || next != "v1.0.0" {
			t.Errorf("replaced=%v next=%q", replaced, next)
		}
		got, _ := os.ReadFile(exe)
		if string(got) != "old" {
			t.Error("бинарник изменён при актуальной версии")
		}
	})

	t.Run("неверная контрольная сумма", func(t *testing.T) {
		fakeServer(t, "v2.0.0", binData, true)
		exe := filepath.Join(t.TempDir(), "tasky")
		os.WriteFile(exe, []byte("old"), 0o755)
		_, _, err := upgradeTo("v1.0.0", exe, nil)
		if err == nil {
			t.Fatal("ожидалась ошибка контрольной суммы")
		}
		got, _ := os.ReadFile(exe)
		if string(got) != "old" {
			t.Error("бинарник изменён при ошибке проверки")
		}
	})

	t.Run("нет ассета", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"tag_name":"v2.0.0","assets":[]}`)
		}))
		apiBase = srv.URL
		defer func() {
			srv.Close()
			apiBase = "https://api.github.com"
		}()
		exe := filepath.Join(t.TempDir(), "tasky")
		os.WriteFile(exe, []byte("old"), 0o755)
		if _, _, err := upgradeTo("v1.0.0", exe, nil); err == nil {
			t.Fatal("ожидалась ошибка отсутствия ассета")
		}
	})

	t.Run("пустая версия", func(t *testing.T) {
		if _, _, err := upgradeTo("", filepath.Join(t.TempDir(), "tasky"), nil); err == nil {
			t.Fatal("ожидалась ошибка пустой версии")
		}
	})
}

func TestUpgradeReporter(t *testing.T) {
	binData := []byte("#!/bin/sh\necho fake tasky\n")
	fakeServer(t, "v2.0.0", binData, false)
	exe := filepath.Join(t.TempDir(), "tasky")
	os.WriteFile(exe, []byte("old"), 0o755)

	var steps []Step
	var sawDownloadFrac bool
	rep := func(step Step, msg string, frac float64) {
		steps = append(steps, step)
		if step == StepDownload && frac > 0 {
			sawDownloadFrac = true
		}
	}
	if _, _, err := upgradeTo("v1.0.0", exe, rep); err != nil {
		t.Fatal(err)
	}
	if len(steps) == 0 {
		t.Fatal("репортер не вызывался")
	}
	if steps[0] != StepCheck {
		t.Fatalf("первый шаг = %v, ожидался StepCheck", steps[0])
	}
	lastDownload := -1
	for i, s := range steps {
		if s == StepDownload {
			lastDownload = i
		}
	}
	// После всех сообщений загрузки должны идти остальные этапы в порядке.
	rest := steps[lastDownload+1:]
	want := []Step{StepChecksum, StepChecksum, StepExtract, StepInstall, StepDone}
	if len(rest) != len(want) {
		t.Fatalf("этапы после загрузки %v, ожидалось %v (все шаги: %v)", rest, want, steps)
	}
	for i := range want {
		if rest[i] != want[i] {
			t.Fatalf("этап %d = %v, ожидалось %v (все шаги: %v)", i, rest[i], want[i], steps)
		}
	}
	if !sawDownloadFrac {
		t.Error("репортер не получил прогресс загрузки с frac>0")
	}
}

// TestUpgradeContextCancel проверяет отмену во время загрузки: бинарник не
// заменяется, возвращается context.Canceled.
func TestUpgradeContextCancel(t *testing.T) {
	binData := make([]byte, 512*1024)
	if _, err := rand.Read(binData); err != nil {
		t.Fatal(err)
	}
	tarBytes := makeTar(t, binData)
	good := sum(tarBytes)

	started := make(chan struct{}, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+Repo+"/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		u := "http://" + r.Host
		fmt.Fprintf(w, `{"tag_name":"v2.0.0","assets":[`+
			`{"name":%q,"browser_download_url":%q},`+
			`{"name":"SHA256SUMS","browser_download_url":%q}]}`,
			assetName(), u+"/bin", u+"/sums")
	})
	mux.HandleFunc("/bin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(tarBytes)))
		_, _ = w.Write(tarBytes[:1024])
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		select {
		case started <- struct{}{}:
		default:
		}
		<-r.Context().Done()
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", good, assetName())
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	oldBase := apiBase
	apiBase = srv.URL
	defer func() { apiBase = oldBase }()

	exe := filepath.Join(t.TempDir(), "tasky")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, _, err := upgradeToContext(ctx, "v1.0.0", exe, nil)
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatal("загрузка не началась")
	}
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ошибка = %v, ожидался context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("обновление не прервалось после отмены")
	}

	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Error("бинарник заменён при отмене загрузки")
	}
}

func TestLatestVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v3.2.1","assets":[]}`)
	}))
	apiBase = srv.URL
	defer func() {
		srv.Close()
		apiBase = "https://api.github.com"
	}()
	v, err := LatestVersion()
	if err != nil {
		t.Fatal(err)
	}
	if v != "v3.2.1" {
		t.Errorf("LatestVersion() = %q", v)
	}
}
