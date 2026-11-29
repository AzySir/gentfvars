package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONToHCL(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		src     string
		want    string
		wantErr bool
	}{
		"object": {
			src: `{"region":"us-west-2","count":2,"enabled":true}`,
			want: `count   = 2
enabled = true
region  = "us-west-2"
`,
		},
		"nested object and list": {
			src: `{"cidrs":["10.0.0.0/16","10.1.0.0/16"],"tags":{"Name":"web","Env":"dev"}}`,
			want: `cidrs = ["10.0.0.0/16", "10.1.0.0/16"]
tags = {
  Env  = "dev"
  Name = "web"
}
`,
		},
		"null attribute": {
			src:  `{"optional":null}`,
			want: "optional = null\n",
		},
		"empty object": {
			src:  `{}`,
			want: "",
		},
		"invalid json": {
			src:     `{`,
			wantErr: true,
		},
		"array root": {
			src:     `[1, 2]`,
			wantErr: true,
		},
		"invalid identifier": {
			src:     `{"not valid": 1}`,
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := jsonToHCL([]byte(tc.src))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("jsonToHCL: %s", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOutputPath(t *testing.T) {
	t.Parallel()
	got, err := outputPath("dir/filename.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != "dir/filename.tfvars" {
		t.Fatalf("got %q", got)
	}
	if _, err := outputPath("filename.tf"); err == nil {
		t.Fatal("expected an error for a non-json path")
	}
}

func TestRunWritesTfvars(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "filename.json")
	if err := os.WriteFile(jsonPath, []byte(`{"region":"us-west-2","count":1}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--json=" + jsonPath}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}

	outPath := filepath.Join(dir, "filename.tfvars")
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := `count  = 1
region = "us-west-2"
`
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if stdout.String() != "Wrote "+outPath+"\n" {
		t.Fatalf("stdout %q", stdout.String())
	}
}

func TestRunPromptsBeforeOverwrite(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "filename.json")
	outPath := filepath.Join(dir, "filename.tfvars")
	original := []byte("region = \"keep-me\"\n")
	if err := os.WriteFile(jsonPath, []byte(`{"region":"us-west-2"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outPath, original, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("no leaves the file unchanged", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json=" + jsonPath}, strings.NewReader("no\n"), &stdout, &stderr)
		if code == 0 {
			t.Fatal("expected a non-zero exit")
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(original) {
			t.Fatalf("file changed to %q", got)
		}
		if !strings.Contains(stderr.String(), "already exists") {
			t.Fatalf("stderr %q", stderr.String())
		}
	})

	t.Run("yes replaces the file", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json=" + jsonPath}, strings.NewReader("yes\n"), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit %d\n%s", code, stderr.String())
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		want := "region = \"us-west-2\"\n"
		if string(got) != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}
