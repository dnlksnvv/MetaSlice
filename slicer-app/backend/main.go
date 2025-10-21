package main

/*
	SlicerA
	The basic 3D model slicer for 3D printer based on GoSlice open souce project

	Author: tobychui

	Notes:
	In theory all tmp files created by this program will be removed by itself after
	program terminate.
*/

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"imuslab.com/SlicerA/mod/aroz"
)

var (
	handler       *aroz.ArozHandler
	tmpFolderPath = flag.String("tmp", "./", "Место для сохранения буферизованных файлов. Будет создана папка tmp в этом пути.")
)

// Kill signal handler. Do something before the system the core terminate.
func SetupCloseHandler() {
	c := make(chan os.Signal, 2)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		log.Println("\r- Остановка MetaSlicer ФКН")

		//Clean up the tmp folder if it exists
		if fileExists(*tmpFolderPath) {
			os.RemoveAll(*tmpFolderPath)
		}
		os.Exit(0)
	}()
}

// Special router to handle js files on Windows 10 invalid mime sissue
func mrouter(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if filepath.Ext(r.RequestURI) == ".js" && fileExists(filepath.Join("./web/", r.RequestURI)) {
			//Requesting a js file
			w.Header().Add("Content-Type", "text/javascript")
			h.ServeHTTP(w, r)
		} else {
			h.ServeHTTP(w, r)
		}
	})
}

func main() {
	handler = aroz.HandleFlagParse(aroz.ServiceInfo{
		Name:         "MetaSlicer ФКН",
		Desc:         "MetaSlicer ФКН",
		Group:        "Утилиты",
		IconPath:     "SlicerA/img/small_icon.png",
		Version:      "1.0.0",
		StartDir:     "SlicerA/index.html",
		SupportFW:    true,
		LaunchFWDir:  "SlicerA/index.html",
		SupportEmb:   true,
		LaunchEmb:    "SlicerA/index.html",
		InitFWSize:   []int{1060, 670},
		InitEmbSize:  []int{1060, 670},
		SupportedExt: []string{".stl"},
	})

	finalTempFolderPath := filepath.Join(*tmpFolderPath, "tmp")
	tmpFolderPath = &finalTempFolderPath

	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", mrouter(fs))

	http.HandleFunc("/slice", handleSlicing)
	http.HandleFunc("/sliced", handleSliceAndDispose)
	http.HandleFunc("/saveGcode", handleSaveGcode)

	SetupCloseHandler()

	log.Println("MetaSlicer ФКН запущен на порту " + handler.Port)
	err := http.ListenAndServe(handler.Port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
