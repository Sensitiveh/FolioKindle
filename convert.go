package main

import (
	"archive/zip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func checkBook(path string) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".epub") {
		return errors.New("请选择 EPUB 文件")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("找不到原书，请重新添加文件")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		return errors.New("无法打开 EPUB，请检查文件是否损坏或有读取权限")
	}
	defer z.Close()
	var total uint64
	container := false
	for _, f := range z.File {
		if f.Flags&1 != 0 {
			return errors.New("不支持加密的 EPUB，请使用无 DRM 的版本")
		}
		if f.UncompressedSize64 > (2<<30)-total {
			return errors.New("解压后超过 2 GB，请拆分后再转换")
		}
		total += f.UncompressedSize64
		if f.Name == "META-INF/container.xml" {
			container = true
		}
	}
	if !container {
		return errors.New("缺少 EPUB 目录文件，请检查原书")
	}
	return nil
}

// The engine writes to a private folder. Only publish complete Palm databases.
func validateOutput(path, format string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var header [86]byte
	var record [40]byte
	invalid := errors.New("输出文件校验失败，请检查原书后重试")
	if _, err = io.ReadFull(f, header[:]); err != nil || string(header[60:68]) != "BOOKMOBI" {
		return invalid
	}
	offset := int64(binary.BigEndian.Uint32(header[78:82]))
	if _, err = f.ReadAt(record[:], offset); err != nil || string(record[16:20]) != "MOBI" {
		return invalid
	}
	version := binary.BigEndian.Uint32(record[36:40])
	if (format == "azw3" && version != 8) || (format == "mobi" && version != 6) {
		return invalid
	}
	return nil
}

// Hard links publish atomically without replacing an existing book. On FAT/exFAT
// (including some readers), fall back to an exclusive copy.
func publish(ctx context.Context, src, stem, ext string) (string, error) {
	for n := 1; ; n++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		name := stem + "." + ext
		if n > 1 {
			name = fmt.Sprintf("%s (%d).%s", stem, n, ext)
		}
		err := os.Link(src, name)
		if err == nil {
			return name, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		out, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		in, err := os.Open(src)
		if err == nil {
			_, err = io.Copy(out, in)
			in.Close()
		}
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			os.Remove(name)
			return "", err
		}
		return name, nil
	}
}

type Output struct {
	Path    string `json:"path"`
	Warning string `json:"warning"`
}

// Epub3-Kindle 0.5.5 exits 1 after writing a book with warnings, 2 on failure.
func convert(ctx context.Context, engine, input, folder, format string) (Output, error) {
	if format != "azw3" && format != "mobi" {
		return Output{}, errors.New("请选择 AZW3 或 MOBI")
	}
	if err := checkBook(input); err != nil {
		return Output{}, err
	}
	if folder == "" {
		folder = filepath.Dir(input)
	}
	if !filepath.IsAbs(folder) {
		return Output{}, errors.New("请重新选择保存位置")
	}
	dir, err := os.MkdirTemp(folder, ".folio-")
	if err != nil {
		return Output{}, errors.New("无法写入，请重新选择可用的保存位置")
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "book."+format)
	source, err := fitBook(ctx, input, dir)
	if err != nil {
		return Output{}, fmt.Errorf("准备 EPUB 失败。%w", err)
	}
	cmd := exec.CommandContext(ctx, engine, source, "-o", tmp)
	hideConsole(cmd)
	// ExitError.Stderr contains bounded diagnostic output from Cmd.Output.
	_, err = cmd.Output()
	var warning string
	if ctx.Err() != nil {
		return Output{}, ctx.Err()
	}
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return Output{}, errors.New("转换引擎未能启动，请重新解压完整应用包")
		}
		detail := strings.TrimSpace(string(exit.Stderr))
		if exit.ExitCode() == 1 && strings.HasPrefix(detail, "warning[W") {
			warning = "已生成，部分内容可能简化，请核对阅读效果"
			if strings.Contains(detail, "warning[W004]") {
				warning = "已生成，部分排版可能因阅读器而异"
			}
		} else {
			if strings.Contains(strings.ToLower(detail), "encrypt") || strings.Contains(strings.ToLower(detail), "drm") {
				return Output{}, errors.New("不支持受保护的内容，请使用无 DRM 的 EPUB")
			}
			if len(detail) > 400 {
				detail = detail[:400] + "…"
			}
			return Output{}, errors.New(strings.TrimSpace("转换失败，请检查 EPUB 内容。 " + detail))
		}
	}
	if err := validateOutput(tmp, format); err != nil {
		return Output{}, err
	}
	name := filepath.Base(input)
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if stem == "" {
		stem = "Book"
	}
	saved, err := publish(ctx, tmp, filepath.Join(folder, stem), format)
	if err != nil && ctx.Err() == nil {
		return Output{}, fmt.Errorf("保存失败，请检查磁盘空间和权限。%w", err)
	}
	return Output{Path: saved, Warning: warning}, err
}
