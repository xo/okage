package filtra

import (
	"archive/tar"
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var (
	flagN    = flag.Int("filtra.n", 2000, "the number of random filters")
	flagSeed = flag.Uint64("filtra.seed", 1, "the seed of the random filters")
)

// root is the root of the repository, seen from this package.
const root = "../.."

// portedCommit is the last commit of filtra that the package filter ports.
const portedCommit = "c9b9bfafe647efbdbe0fe7ccea916a12e5dc1c1e"

// oraclePath is the path of the oracle program, and upstreamDir the copy of
// filtra at the ported commit. skipReason is set when the oracle cannot be
// built, and each test skips with it.
var oraclePath, upstreamDir, skipReason string

func TestMain(m *testing.M) {
	flag.Parse()
	oraclePath, upstreamDir, skipReason = build()
	os.Exit(m.Run())
}

// build unpacks filtra at the ported commit into .cache/filtra/upstream,
// changes its dispatch to the level Fallback, and builds the oracle with
// cargo into .cache/filtra/target. It returns the path of the program and
// of the copy, or the reason that it cannot be built.
func build() (string, string, string) {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		return "", "", "cargo is not installed"
	}
	cache, err := filepath.Abs(filepath.Join(root, ".cache", "filtra"))
	if err != nil {
		return "", "", err.Error()
	}
	checkout := filepath.Join(root, "upstream", "filtra")
	if _, err := os.Stat(checkout); err != nil {
		return "", "", "the checkout upstream/filtra is missing"
	}
	upstream := filepath.Join(cache, "upstream")
	if err := unpack(checkout, upstream); err != nil {
		return "", "", fmt.Sprintf("unpacking filtra at %s: %v", portedCommit, err)
	}
	if err := fallback(upstream); err != nil {
		return "", "", fmt.Sprintf("changing the dispatch of filtra: %v", err)
	}
	manifest := filepath.Join("rust", "Cargo.toml")
	out, err := exec.CommandContext(context.Background(), cargo, "build", "--release", "--quiet",
		"--manifest-path", manifest, "--target-dir", filepath.Join(cache, "target")).CombinedOutput()
	if err != nil {
		return "", "", fmt.Sprintf("cargo cannot build the oracle: %v\n%s", err, out)
	}
	return filepath.Join(cache, "target", "release", "okage-filtra-oracle"), upstream, ""
}

// unpack writes the files of filtra at the ported commit into dir, with git
// archive. It removes dir first, so the copy holds nothing else.
func unpack(checkout, dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	cmd := exec.CommandContext(context.Background(), "git", "-C", checkout, "archive", portedCommit)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git archive: %w: %s", err, stderr.Bytes())
	}
	tr := tar.NewReader(bytes.NewReader(b))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name := filepath.Clean(h.Name)
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("the archive holds the path %s", h.Name)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
	}
}

// fallbackCfg is the condition of filtra_kernels/src/mul_q15.rs that leaves
// out the implementation of MulQ15 for Fallback on x86 and aarch64.
const fallbackCfg = `#[cfg(not(any(
    all(target_arch = "aarch64", target_feature = "neon"),
    all(
        any(target_arch = "x86", target_arch = "x86_64"),
        target_feature = "sse2",
        target_feature = "fxsr"
    ),
    all(target_arch = "wasm32", target_feature = "simd128")
)))]
`

// fallbackDispatch replaces the macro of filtra_kernels/src/dispatch.rs. It
// runs each kernel with the token of Fallback.
const fallbackDispatch = `// The oracle of okage runs each kernel at the level Fallback (D108).
macro_rules! dispatch {
    ($simd:pat => $op:expr) => {{
        use fearless_simd::Simd;

        let token = fearless_simd::Fallback::new();
        token.vectorize(
            #[inline(always)]
            || {
                let $simd = token;
                $op
            },
        )
    }};
}

pub(crate) use dispatch;
`

// fallback changes the copy of filtra in dir so that each kernel runs at the
// level Fallback.
func fallback(dir string) error {
	kernels := filepath.Join(dir, "filtra_kernels", "src")
	if err := os.WriteFile(filepath.Join(kernels, "dispatch.rs"), []byte(fallbackDispatch), 0o644); err != nil {
		return err
	}
	p := filepath.Join(kernels, "mul_q15.rs")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(b)
	for _, item := range []string{"use fearless_simd::Fallback;", "impl MulQ15 for Fallback {"} {
		if !strings.Contains(s, fallbackCfg+item) {
			return fmt.Errorf("mul_q15.rs has no condition before %q", item)
		}
		s = strings.Replace(s, fallbackCfg+item, item, 1)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}

// answer is one answer of the oracle.
type answer struct {
	// status is 0 for a result, 1 for an error and 2 for a panic of filtra.
	status byte
	// data holds the result, or the message.
	data []byte
}

// The values of answer.status.
const (
	statusOK    = 0
	statusError = 1
	statusPanic = 2
)

// ask sends each question to the oracle as one line of JSON and returns the
// answers in the same order.
func ask[Q any](t *testing.T, questions []Q) []answer {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), oraclePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	errc := make(chan error, 1)
	go func() {
		w := bufio.NewWriter(in)
		enc := json.NewEncoder(w)
		for i := range questions {
			if err := enc.Encode(&questions[i]); err != nil {
				errc <- err
				return
			}
		}
		if err := w.Flush(); err != nil {
			errc <- err
			return
		}
		errc <- in.Close()
	}()
	r := bufio.NewReader(out)
	answers := make([]answer, len(questions))
	for i := range questions {
		var n uint32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
			t.Fatalf("reading answer %d of the oracle: %v\n%s", i, err, stderr.Bytes())
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(r, b); err != nil {
			t.Fatalf("reading answer %d of the oracle: %v\n%s", i, err, stderr.Bytes())
		}
		if n == 0 {
			t.Fatalf("answer %d of the oracle is empty", i)
		}
		answers[i] = answer{status: b[0], data: b[1:]}
	}
	if err := <-errc; err != nil {
		t.Fatalf("writing to the oracle: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("the oracle failed: %v\n%s", err, stderr.Bytes())
	}
	return answers
}

// firstDiff describes the first byte that differs between got and want, two
// pixmaps of width pixels in a row.
func firstDiff(got, want []byte, width uint32) string {
	if len(got) != len(want) {
		return fmt.Sprintf("okage gives %d bytes, the oracle %d", len(got), len(want))
	}
	count, first := 0, -1
	for i := range got {
		if got[i] != want[i] {
			count++
			if first < 0 {
				first = i
			}
		}
	}
	px := first / 4
	return fmt.Sprintf("%d bytes differ, the first in the pixel (%d, %d): okage %v, oracle %v",
		count, px%int(width), px/int(width), got[px*4:px*4+4], want[px*4:px*4+4])
}
