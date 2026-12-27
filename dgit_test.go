// See LICENSE file for copyright and license details

package dgit

import (
	"html/template"
	"io"
	"strings"
	"testing"

	"djmo.ch/dgit/data"
)

func TestHumanizeBytes(t *testing.T) {
	tmpl, err := template.New("blob").Funcs(funcMap).Parse("{{.Blob.Size | HumanizeBytes}}")
	if err != nil {
		t.Fatal(err)
	}

	for size, want := range map[int64]string{0: "0 B", 1500: "1.5 kB", 5_000_000_000: "5.0 GB"} {
		var out strings.Builder
		if err := tmpl.Execute(&out, data.BlobData{Blob: data.Blob{Size: size}}); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != want {
			t.Errorf("HumanizeBytes(%d) = %q, want %q", size, got, want)
		}
	}

	if err := tmpl.Execute(io.Discard, data.BlobData{Blob: data.Blob{Size: -1}}); err == nil {
		t.Error("expected an error for a negative size")
	}
}
