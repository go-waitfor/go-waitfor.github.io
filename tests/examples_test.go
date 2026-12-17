package checks

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Use the highlighted HTML, including the tabs, as the reader's source of truth.
func examples(t *testing.T, route string) map[string]string {
	t.Helper()
	p := readPage(t, filepath.Join(output, route, "index.html"))
	blocks := map[string]string{}
	for key, parts := range p.examples {
		src := strings.Join(parts, "\n")
		if strings.HasSuffix(key, ".sh") {
			script := exec.Command("sh", "-n")
			script.Stdin = strings.NewReader(src)
			if out, err := script.CombinedOutput(); err != nil {
				t.Fatalf("%s %s: %v\n%s", route, key, err, out)
			}
		}
		blocks[key] = src
	}
	return blocks
}

func shell(t *testing.T, dir, script string, want int) string {
	t.Helper()
	if strings.TrimSpace(script) == "" {
		t.Fatal("missing example")
	}
	cmd := exec.CommandContext(t.Context(), "sh", "-eu", "-c", script)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want {
		t.Fatalf("expected status %d, got %v\n%s\n%s%s", want, err, script, stdout.String(), stderr.String())
	}
	return strings.TrimSpace(stdout.String())
}

func expect(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func contains(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q in %s", s, got)
		}
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func prepare(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOBIN", filepath.Join(tmp, "bin"))
	t.Setenv("PATH", os.Getenv("GOBIN")+":"+os.Getenv("PATH"))
	for _, v := range []string{"RESOURCE", "ATTEMPTS", "INTERVAL", "MAX_INTERVAL"} {
		t.Setenv("WAITFOR_"+v, "")
	}
	return tmp
}

func TestCLI(t *testing.T) {
	dir := prepare(t)
	install := examples(t, "installation")
	quick := examples(t, "quick-start")
	// In one shell, just like copying the blocks in order. The last two
	// commands deliberately fail, then print the status in the next line.
	journey := strings.Join([]string{
		quick["create-a-test-directory.sh"], quick["wait-for-a-file.sh"],
		"set +e", quick["try-a-failed-check.sh"], quick["check-the-childs-exit-status.sh"],
		"test ! -e child-ran",
	}, "\n")
	check := func(t *testing.T, bin string, versioned bool) {
		t.Helper()
		t.Setenv("BIN", bin)
		setup := "export PATH=\"$BIN:$PATH\"\n"
		expect(t, shell(t, dir, setup+"command -v waitfor", 0), filepath.Join(bin, "waitfor"))
		help := shell(t, dir, setup+"\n"+install["verify-the-cli.sh"], 0)
		contains(t, help, "--resource value, -r value", "--attempts value, -a value",
			"--interval", "--max-interval", "--help, -h", "WAITFOR_RESOURCE",
			"WAITFOR_ATTEMPTS", "WAITFOR_INTERVAL", "WAITFOR_MAX_INTERVAL",
			"default: 5)", "default: 5s", "default: 1m0s")
		if strings.Contains(help, "--version, -v") != versioned || strings.Contains(help, "--timeout") {
			t.Errorf("unexpected CLI flags: %s", help)
		}
		expect(t, shell(t, dir, setup+"\n"+journey, 0), "Ready\n1\nChild did not run\n7")
	}
	shell(t, dir, install["build-from-source.sh"], 0)
	expect(t, shell(t, dir, "git -C cli rev-parse HEAD", 0), "b25c8845951286e19d2a7ba98390a3ca8d1c40a2")
	check(t, os.Getenv("GOBIN"), false)
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		script := install["command-line-tool.sh"]
		out := shell(t, dir, script+"\nprintf '\\n%s\\n' \"$bin\"", 0)
		contains(t, out, "waitfor_linux_amd64.tar.gz: OK", "waitfor version 2.0.0")
		bin := out[strings.LastIndex(out, "\n")+1:]
		check(t, bin, true)
		// Replay the same archive with an incorrect checksum. Extraction
		// must be skipped even in a shell without errexit.
		write(t, bin, "checksums.txt", strings.Repeat("0", 64)+"  waitfor_linux_amd64.tar.gz\n")
		bad := strings.Replace(script, "https://github.com/go-waitfor/cli/releases/download/v2.0.0", "file://$BIN", 1)
		shell(t, dir, "set +e\n"+bad+"\nstatus=$?\ntest ! -f \"$bin/waitfor\" || exit 99\nexit \"$status\"", 1)
		t.Log("verified both installs, rejected bad checksum, successful wait, suppressed child (1) and child exit (7)")
	} else {
		t.Log("Linux amd64 download skipped on this platform")
	}
	shell(t, dir, "waitfor -r file://./cli/go.mod --interval 0 echo unexpected", 1)
	expect(t, shell(t, dir, "WAITFOR_RESOURCE=file://./missing waitfor -a 1 -r file://./cli/go.mod echo override", 0), "override")
	checkServices(t)
}

func TestStandalone(t *testing.T) {
	dir := prepare(t)
	src := examples(t, "standalone")["build-waitfor-fs.sh"]
	expect(t, shell(t, dir, src, 0), "Ready")
	expect(t, shell(t, dir, "git -C contrib rev-parse HEAD", 0), "4e9102f32e3af0ef2de6569c7a112c93ede44614")
	matches, err := filepath.Glob(dir + "/*/waitfor-fs")
	if err != nil || len(matches) != 1 {
		t.Fatalf("missing waitfor-fs build: %v (%v)", matches, err)
	}
	t.Setenv("FS", matches[0])
	contains(t, shell(t, dir, "\"$FS\" --help 2>&1", 0), "-quiet", "-version",
		"-attempts", "default 0, unlimited", "-interval", "default 1s", "-timeout", "default 30s")
	write(t, dir, "a b", "")
	write(t, dir, "-ready", "")
	expect(t, shell(t, dir, "\"$FS\" --attempts 1 'a b'\n\"$FS\" -- -ready", 0), "")
	shell(t, dir, "\"$FS\" --attempts 1 'a%20b'", 1)
	shell(t, dir, "\"$FS\" --timeout 0s ready", 2)
}

func TestPrograms(t *testing.T) {
	// These standalone modules have no Git history, even if TMPDIR is inside a checkout.
	t.Setenv("GOFLAGS", "-buildvcs=false")
	prepare(t)
	lib := examples(t, "go-library")
	custom := examples(t, "custom-checks")
	for _, tc := range []struct{ name, setup, src, run, want string }{
		{"file", lib["create-a-module.sh"], lib["run-a-check.go"], lib["run-a-check.sh"], "Ready"},
		{"custom", "go mod init example.com/custom\n" + examples(t, "installation")["go-library.sh"],
			custom["define-a-resource.go"], custom["run-the-example.sh"], "Mode configured"},
		{"app", lib["create-a-module.sh"] + "\n" + lib["add-an-http-check.sh"] + "\ngo get github.com/go-waitfor/waitfor-postgres/v2@v2.0.0",
			examples(t, "")["quick-example.go"], "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			shell(t, dir, tc.setup, 0)
			write(t, dir, "main.go", tc.src)
			shell(t, dir, "go build -mod=readonly -o demo .", 0)
			if tc.name == "app" {
				if os.Getenv("CHECK_DB") != "postgresql" {
					t.Log("compiled only; set CHECK_DB=postgresql with a local app database to run")
					return
				}
				fixture(t, dir)
				expect(t, shell(t, dir, "./demo", 0), "app started")
				return
			}
			expect(t, shell(t, dir, tc.run, 0), tc.want)
			if tc.name == "custom" {
				shell(t, dir, "APP_MODE= ./demo", 1)
			}
			if tc.name == "file" {
				// Compile the guide's replacement snippet in the displayed program.
				before, _, ok := strings.Cut(tc.src, "err = runner.Test(")
				if !ok {
					t.Fatal("missing Test replacement point")
				}
				write(t, dir, "main.go", before+lib["inspect-individual-results.go"]+"\n}\n")
				expect(t, shell(t, dir, "go run -mod=readonly .", 1), "check 0: attempts=1 ready=true\ncheck 1: attempts=1 ready=false")
			}
		})
	}
}

// Supply the surrounding scope for the three smaller Go fragments. The
// command snippet runs "go test ./..." in this disposable module.
func TestSnippets(t *testing.T) {
	prepare(t)
	dir := t.TempDir()
	t.Setenv("GOFLAGS", "-buildvcs=false")
	fixture(t, dir)
	lib := examples(t, "go-library")
	shell(t, dir, lib["create-a-module.sh"]+"\n"+lib["add-an-http-check.sh"], 0)
	src := fmt.Sprintf(`package main
import (
	"context"
	"os"
	"time"
	"github.com/go-waitfor/waitfor-fs/v2"
	waithttp "github.com/go-waitfor/waitfor-http/v2"
	"github.com/go-waitfor/waitfor/v2"
)
func main() {
	%s
	if err != nil { panic(err) }
	%s
	if err != nil { panic(err) }
	ctx, targets := context.Background(), program.Resources
	{
		%s
		if err != nil { panic(err) }
	}
}
`, lib["add-an-http-check.go"], examples(t, "go-api")["run-a-command.go"],
		examples(t, "retries")["set-a-deadline-in-go.go"])
	write(t, dir, "main.go", src)
	contains(t, shell(t, dir, "go run -mod=readonly .", 0), "example.com/readiness")
}

// Dependencies for the literal localhost commands in the guides.
func fixture(t *testing.T, dir string) {
	ln, err := net.Listen("tcp4", "127.0.0.1:18080")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	write(t, dir, "config.json", "{}")
	write(t, dir, "app", "#!/bin/sh\necho 'app started'\n")
	if err := os.Chmod(filepath.Join(dir, "app"), 0700); err != nil {
		t.Fatal(err)
	}
}

func checkServices(t *testing.T) {
	t.Helper()
	// Keep the installed CLI's source checkout out of the sample Go module.
	dir := t.TempDir()
	fixture(t, dir)
	write(t, dir, "package.json", "{\"scripts\":{\"test\":\"echo npm-ready\"}}")
	write(t, dir, "go.mod", "module example.com/test\n\ngo 1.26\n")
	write(t, dir, "app_test.go", "package app\nimport \"testing\"\nfunc TestReady(t *testing.T) {}\n")
	commands := examples(t, "command-line")
	for key, script := range commands {
		want := "ok"
		if key == "check-one-resource.sh" {
			want = "npm-ready"
		}
		if out := shell(t, dir, script, 0); !strings.Contains(out, want) {
			t.Errorf("%s: %s", key, out)
		}
	}
	expect(t, shell(t, dir, examples(t, "troubleshooting")[".sh"], 0), "Ready")
	expect(t, shell(t, dir, examples(t, "retries")["limit-attempts.sh"], 0), "app started")

	sleeper := exec.CommandContext(t.Context(), "sleep", "30")
	if err := sleeper.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { sleeper.Process.Kill(); sleeper.Wait() }()
	guide := examples(t, "integrations")
	db := os.Getenv("CHECK_DB")
	for _, slug := range []string{"http", "filesystem", "process", "postgresql", "mysql", "mongodb"} {
		code := guide[slug+".sh"]
		expect(t, examples(t, "integrations/"+slug)[".sh"], code)
		switch slug {
		case "postgresql", "mysql", "mongodb":
			if db != slug {
				t.Logf("%s syntax checked only; set CHECK_DB=%s with a local server to run", slug, slug)
				continue
			}
		}
		expect(t, shell(t, dir, code, 0), "app started")
		t.Logf("ran %s example", slug)
	}
	home := examples(t, "")["quick-example.sh"]
	if db == "postgresql" {
		expect(t, shell(t, dir, home, 0), "app started")
	} else {
		t.Log("home command needs PostgreSQL")
	}
	if db != "" && db != "postgresql" && db != "mysql" && db != "mongodb" {
		t.Fatalf("unknown CHECK_DB %s", db)
	}
}
