package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var percentageLimit = regexp.MustCompile(`(?i)^\s*max-width\s*:\s*((?:100|[1-9][0-9]?(?:\.[0-9]+)?)%)\s*;?\s*$`)

// KF8 projection strips max-width. Translate a lone percentage limit on an
// otherwise unsized image, leaving explicit dimensions and other styles alone.
func fitImages(src []byte) []byte {
	if !bytes.Contains(bytes.ToLower(src), []byte("max-width")) {
		return src
	}
	z := html.NewTokenizer(bytes.NewReader(src))
	var out bytes.Buffer
	pos, last := 0, 0
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		start := pos
		pos += len(z.Raw())
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		tok := z.Token()
		if tok.Data != "img" {
			continue
		}
		style := -1
		for i, a := range tok.Attr {
			if a.Key == "width" || a.Key == "height" {
				style = -1
				break
			}
			if a.Key == "style" {
				style = i
			}
		}
		if style < 0 {
			continue
		}
		m := percentageLimit.FindStringSubmatch(tok.Attr[style].Val)
		if m == nil {
			continue
		}
		tok.Attr[style].Val = "width: " + m[1]
		out.Write(src[last:start])
		out.WriteString(tok.String())
		last = pos
	}
	if last == 0 {
		return src
	}
	out.Write(src[last:])
	return out.Bytes()
}

// Only create a temporary EPUB if a chapter actually changes. Copy other
// entries, including images and fonts, as compressed data without extraction.
func fitBook(ctx context.Context, input, dir string) (string, error) {
	z, err := zip.OpenReader(input)
	if err != nil {
		return "", err
	}
	defer z.Close()
	tmp := filepath.Join(dir, "input.epub")
	var w *zip.Writer
	var dest *os.File
	copied := 0
	for i, f := range z.File {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		ext := strings.ToLower(filepath.Ext(f.Name))
		if (ext != ".xhtml" && ext != ".html" && ext != ".htm") || f.UncompressedSize64 > 8<<20 {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return "", err
		}
		src, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return "", err
		}
		updated := fitImages(src)
		if bytes.Equal(src, updated) {
			continue
		}
		if w == nil {
			dest, err = os.Create(tmp)
			if err != nil {
				return "", err
			}
			defer dest.Close()
			w = zip.NewWriter(dest)
		}
		for _, other := range z.File[copied:i] {
			if err := w.Copy(other); err != nil {
				return "", err
			}
		}
		entry, err := w.Create(f.Name)
		if err != nil {
			return "", err
		}
		if _, err = entry.Write(updated); err != nil {
			return "", err
		}
		copied = i + 1
	}
	if w == nil {
		return input, nil
	}
	for _, f := range z.File[copied:] {
		if err := w.Copy(f); err != nil {
			return "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return tmp, nil
}
