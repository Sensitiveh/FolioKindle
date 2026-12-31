package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRejectInvalid(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "broken.epub")
	if err := os.WriteFile(bad, []byte("not a book"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range [][2]string{{bad, "mobi"}, {bad, "../bad"}, {bad + ".pdf", "azw3"}, {"relative.epub", "azw3"}} {
		if _, err := convert(context.Background(), "", tc[0], "", tc[1]); err == nil {
			t.Errorf("accepted %v", tc)
		}
	}
	if err := validateOutput(bad, "mobi"); err == nil {
		t.Fatal("accepted truncated file")
	}
}

func TestPublish(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "source")
	stem := filepath.Join(dir, "书")
	if err := os.WriteFile(src, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stem+".mobi", []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := publish(context.Background(), src, stem, "mobi")
	if err != nil || out != stem+" (2).mobi" {
		t.Fatal(out, err)
	}
	if b, _ := os.ReadFile(stem + ".mobi"); string(b) != "old" {
		t.Fatal("overwritten")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := publish(ctx, src, stem, "azw3"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// Decode PalmDOC records independently of the converter, up to the declared
// text length, ignoring trailing index data and multi-byte overlap.
func readFixture(t *testing.T, data []byte, format string) {
	t.Helper()
	u16 := func(i int) int { return int(binary.BigEndian.Uint16(data[i:])) }
	u32 := func(i int) int { return int(binary.BigEndian.Uint32(data[i:])) }
	record := func(i int) int { return u32(78 + 8*i) }
	index := 0
	if format == "mobi" {
		for index < u16(76) && !bytes.HasPrefix(data[record(index):], []byte("BOUNDARY")) {
			index++
		}
		if index >= u16(76)-1 {
			t.Fatal("missing KF8 section")
		}
		index++
	}
	h := record(index)
	if u16(h) != 2 || u16(h+8) < 3 || u32(h+36) != 8 {
		t.Fatal("unexpected KF8 header")
	}

	var text []byte
	for i := 1; i <= u16(h+8); i++ {
		raw := data[record(index+i):record(index+i+1)]
		end := min(i*u16(h+10), u32(h+4))
		for len(text) < end {
			b := raw[0]
			raw = raw[1:]
			switch {
			case b >= 1 && b <= 8:
				text = append(text, raw[:b]...)
				raw = raw[b:]
			case b < 128:
				text = append(text, b)
			case b >= 192:
				text = append(text, ' ', b^128)
			default:
				pair := int(b&63)*256 + int(raw[0])
				raw = raw[1:]
				for n := 0; n < (pair&7)+3; n++ {
					text = append(text, text[len(text)-(pair>>3)])
				}
			}
		}
	}
	if bytes.Count(text, []byte("「風從海上來，船兒慢慢靠岸。」——這是第幾封信？")) != 220 {
		t.Fatal("truncated or corrupt Chinese text")
	}
	for _, s := range []string{"width: 80%", "終章：晚安，世界！", "海风吹过邮局的窗台", "灯塔亮了", "A letter from the island"} {
		if !bytes.Contains(text, []byte(s)) {
			t.Fatalf("missing text %s: %s", s, text)
		}
	}
	for _, s := range []string{"岛上来信", "清晨", "夜航", "\xff\xd8\xff"} {
		if !bytes.Contains(data, []byte(s)) {
			t.Fatalf("missing metadata, navigation or image %q", s)
		}
	}
}

func TestEndToEnd(t *testing.T) {
	engine := os.Getenv("FOLIO_ENGINE")
	if engine == "" {
		t.Skip("run python scripts/build.py to test the bundled engine")
	}
	python := os.Getenv("FOLIO_PYTHON")
	if python == "" {
		python = "python3"
	}
	for _, v := range []string{"2", "3"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "岛上 来信.EPUB")
		if b, err := exec.Command(python, "scripts/fixture.py", path, v).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
		before, _ := os.ReadFile(path)
		app := &App{ctx: context.Background(), engine: engine}
		if books := app.Books([]string{path, path + ".pdf"}); len(books) != 1 || books[0].Size == 0 {
			t.Fatal(books)
		}
		dest := ""
		for _, format := range []string{"mobi", "azw3"} {
			output, err := app.Convert(path, dest, format)
			if err != nil {
				t.Fatal(err)
			}
			t.Log("EPUB " + v + " -> " + format)
			if (v == "2") != (output.Warning != "") {
				t.Fatalf("unexpected warning for EPUB %s: %q", v, output.Warning)
			}
			data, err := os.ReadFile(output.Path)
			if err != nil {
				t.Fatal(err)
			}
			readFixture(t, data, format)
			if dest != "" && filepath.Dir(output.Path) != dest {
				t.Fatal("wrong output directory")
			}
			dest = t.TempDir()
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := convert(ctx, engine, path, "", "mobi"); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if tmp, _ := filepath.Glob(filepath.Join(dir, ".folio-*")); len(tmp) != 0 {
			t.Fatal(tmp)
		}
		if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
			t.Fatal("original changed")
		}
	}
}
