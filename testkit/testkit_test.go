package testkit

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFiles(t *testing.T) {
	dir := WriteFiles(t, map[string]string{"a.txt": "A", "sub/b.txt": "B"})
	Equal(t, "B", ReadFile(t, filepath.Join(dir, "sub", "b.txt")))

	wd := MustValue(os.Getwd())(t)
	NoError(t, os.Chdir(t.TempDir()))
	t.Cleanup(func() { _ = os.Chdir(wd) })

	t.Setenv("UPDATE_FILES", "1")
	EqualFile(t, "out/lead.json", []byte(`{"id":1}`))
	t.Setenv("UPDATE_FILES", "0")
	EqualFile(t, "out/lead.json", []byte(`{"id":1}`))
	FailsSoft(t, func(tb testing.TB) { EqualFile(tb, "out/lead.json", []byte(`{"id":2}`)) })
	FailsHard(t, func(tb testing.TB) { EqualFile(tb, "nope.txt", nil) })
}

func TestFakeClock(t *testing.T) {
	clock := NewFakeClock(time.Time{})
	start := clock.Now()
	Equal(t, 2024, start.Year())
	Equal(t, start.Add(time.Hour), clock.Advance(time.Hour))
	clock.Set(start)
	Equal(t, start, clock.Now())
}

func TestCasesAndLogger(t *testing.T) {
	var order []string
	Cases(t, map[string]string{"b": "B", "a": "A"}, func(t *testing.T, want string) {
		order = append(order, want)
		log.New(LogWriter(t), "", 0).Printf("running case %s", want)
	})
	DeepEqual(t, []string{"A", "B"}, order)
}

func TestErrorPaths(t *testing.T) {
	// A path below a regular file cannot be created.
	blocker := filepath.Join(WriteFiles(t, map[string]string{"file": "x"}), "file")

	FailsHard(t, func(tb testing.TB) { ReadFile(tb, filepath.Join(blocker, "missing")) })

	wd := MustValue(os.Getwd())(t)
	NoError(t, os.Chdir(filepath.Dir(blocker)))
	t.Cleanup(func() { _ = os.Chdir(wd) })

	t.Setenv("UPDATE_FILES", "1")
	FailsHard(t, func(tb testing.TB) { EqualFile(tb, "../file/out.txt", nil) })
	t.Setenv("UPDATE_FILES", "0")

	FailsHard(t, func(tb testing.TB) { JSONEqual(tb, `{`, `{}`) })
	FailsHard(t, func(tb testing.TB) { MustJSON(tb, make(chan int)) })
	FailsHard(t, func(tb testing.TB) { DecodeJSON[int](tb, 42) })
	Equal(t, 7, DecodeJSON[int](t, []byte("7")))
	Equal(t, 8, DecodeJSON[int](t, strings.NewReader("8")))

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := MustValue(io.ReadAll(r.Body))(t)
		_, _ = w.Write(body)
	})
	FailsHard(t, func(tb testing.TB) { Serve(tb, h, http.MethodGet, "/", nil, "only-key") })
	Equal(t, "text", Serve(t, h, http.MethodPost, "/", "text").Body.String())
	Equal(t, "bytes", Serve(t, h, http.MethodPost, "/", []byte("bytes")).Body.String())
	Equal(t, "reader", Serve(t, h, http.MethodPost, "/", strings.NewReader("reader")).Body.String())

	resp := Response(http.StatusAccepted, "", "X-Request-ID", "abc")
	Equal(t, "", Serve(t, h, http.MethodGet, "/", nil).Body.String())
	Equal(t, "abc", resp.Header.Get("X-Request-ID"))
}

func TestWriteFilesError(t *testing.T) {
	// A NUL byte makes the directory invalid; "." makes the file path a directory.
	FailsHard(t, func(tb testing.TB) { WriteFiles(tb, map[string]string{"bad\x00dir/file": "x"}) })
	FailsHard(t, func(tb testing.TB) { WriteFiles(tb, map[string]string{".": "x"}) })
}

func TestEqualFileUpdateError(t *testing.T) {
	wd := MustValue(os.Getwd())(t)
	NoError(t, os.Chdir(t.TempDir()))
	t.Cleanup(func() { _ = os.Chdir(wd) })
	t.Setenv("UPDATE_FILES", "1")

	FailsHard(t, func(tb testing.TB) { EqualFile(tb, "bad\x00dir/out.txt", nil) })

	EqualFile(t, "dir/out.txt", []byte("x"))
	FailsHard(t, func(tb testing.TB) { EqualFile(tb, "dir", []byte("x")) })
}
