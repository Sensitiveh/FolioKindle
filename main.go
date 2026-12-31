package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed ui
var assets embed.FS

type App struct {
	ctx    context.Context
	engine string
	mu     sync.Mutex
	cancel context.CancelFunc
	idle   chan struct{}
}

func (a *App) PickBooks() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 EPUB 电子书", Filters: []runtime.FileFilter{{DisplayName: "EPUB", Pattern: "*.epub;*.EPUB"}},
	})
}

func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "选择保存位置", CanCreateDirectories: true})
}

type Book struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func (a *App) Books(paths []string) []Book {
	books := []Book{}
	for _, path := range paths {
		if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".epub") {
			continue
		}
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() {
			books = append(books, Book{filepath.Clean(path), filepath.Base(path), info.Size()})
		}
	}
	return books
}

func (a *App) Convert(path, folder, format string) (Output, error) {
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return Output{}, errors.New("正在处理其他书籍")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Minute)
	a.cancel = cancel
	a.idle = make(chan struct{})
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.cancel = nil
		close(a.idle)
		a.mu.Unlock()
	}()
	saved, err := convert(ctx, a.engine, path, folder, format)
	if errors.Is(err, context.Canceled) {
		return Output{}, nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Output{}, errors.New("转换超过 10 分钟，请检查原书或拆分后重试")
	}
	return saved, err
}

func (a *App) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) shutdown(context.Context) {
	a.mu.Lock()
	idle := a.idle
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
	if idle != nil {
		<-idle
	}
}

func (a *App) Reveal(path string) error {
	ext := filepath.Ext(path)
	if !filepath.IsAbs(path) || (ext != ".azw3" && ext != ".mobi") {
		return errors.New("请选择已生成的电子书")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("文件已移动或删除")
	}
	return reveal(path)
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	a := &App{engine: filepath.Join(filepath.Dir(exe), engineName)}
	ui, err := fs.Sub(assets, "ui")
	if err != nil {
		log.Fatal(err)
	}
	err = wails.Run(&options.App{
		Title: "折页 · FolioKindle", Width: 900, Height: 610, MinWidth: 760, MinHeight: 520,
		AssetServer:      &assetserver.Options{Assets: ui},
		BackgroundColour: options.NewRGB(247, 249, 249),
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		OnStartup:        func(ctx context.Context) { a.ctx = ctx },
		OnShutdown:       a.shutdown, Bind: []interface{}{a},
	})
	if err != nil {
		log.Fatal(err)
	}
}
