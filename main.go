package main

import (
	"context"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"legado-mygo/internal/engine"
	"legado-mygo/internal/store"
	"legado-mygo/internal/uiapp"
)

func main() {
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatalf("获取数据目录失败: %v", err)
	}
	dbPath := filepath.Join(dataDir, "legado.db")
	st, err := store.Open(context.Background(), dbPath)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer st.Close()

	svc := engine.NewBookService(st)
	app := uiapp.NewApp(st, svc)

	mygo.KeepState(app)
	mygo.App.OnOpenURL(func(rawURL string) {
		app.HandleOpenURL(rawURL)
	})
	mygo.App.OnOpenFile(func(path string) {
		_ = app.ImportLocalFile(path)
	})
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "阅读 MyGo",
			Width:   420,
			Height:  820,
			Content: ui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
