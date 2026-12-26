//go:build darwin || linux

package skill

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestParseSkillMdFIFOOneWriter(t *testing.T) {
	const roleEnv = "SK_TEST_FIFO_ROLE"
	const pathEnv = "SK_TEST_FIFO_PATH"
	const shapeEnv = "SK_TEST_FIFO_SHAPE"
	role := os.Getenv(roleEnv)
	if role != "" {
		path := os.Getenv(pathEnv)
		description := "short"
		body := strings.Repeat("b", 128<<10)
		if os.Getenv(shapeEnv) == "long-header" {
			description = strings.Repeat("x", 30<<10)
			body = ""
		}
		if role == "reader" {
			meta, err := parseSkillMd(path)
			if err != nil || meta.Name != "streamed" || meta.Description != description {
				t.Fatalf("wrong streamed metadata: %v", err)
			}
			return
		}
		if role == "writer" {
			file, err := os.OpenFile(path, os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			_, writeErr := file.WriteString("---\nname: streamed\ndescription: " + description + "\n---\n" + body)
			closeErr := file.Close()
			if writeErr != nil || closeErr != nil {
				t.Fatalf("stream writer did not complete: %v / %v", writeErr, closeErr)
			}
			return
		}
		t.Fatalf("unexpected role %q", role)
	}
	for _, shape := range []string{"long-header", "short-header-long-body"} {
		t.Run(shape, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "SKILL.md")
			if err := syscall.Mkfifo(path, 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			child := func(role string) *exec.Cmd {
				cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestParseSkillMdFIFOOneWriter$")
				cmd.Env = append(os.Environ(), roleEnv+"="+role, pathEnv+"="+path, shapeEnv+"="+shape)
				return cmd
			}
			reader := child("reader")
			var result bytes.Buffer
			reader.Stdout = &result
			reader.Stderr = &result
			if err := reader.Start(); err != nil {
				t.Fatal(err)
			}
			writer := child("writer")
			writerResult, writerErr := writer.CombinedOutput()
			readerErr := reader.Wait()
			if writerErr != nil || readerErr != nil {
				t.Fatalf("one-writer FIFO failed: reader=%v %s; writer=%v %s", readerErr, result.String(), writerErr, writerResult)
			}
		})
	}
}

func TestLargeFrontMatterFallbackUsesOpenedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "SKILL.md")
	openedDoc := "---\nname: original\ndescription: " + strings.Repeat("x", 30<<10) + "\n---"
	if err := os.WriteFile(path, []byte(openedDoc), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Errorf("close opened fixture: %v", err)
		}
	}()
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("---\nname: replacement\n---"), 0600); err != nil {
		t.Fatal(err)
	}
	want, ok := extractFrontMatter([]byte(openedDoc))
	got, found, err := readSkillFileFrontMatter(file)
	if err != nil || found != ok || !bytes.Equal(got, want) {
		t.Fatalf("fallback did not use opened file: %v", err)
	}
}
