package main

import (
	"fmt"
	"io"
	"os"

	metaslicer "metaslicer.local/core"
	"metaslicer.local/core/data"

	flag "github.com/spf13/pflag"
)

var Version = "unknown development version"

func main() {
	o := data.ParseFlags()

	if o.MetaSlicer.PrintVersion {
		printVersion(os.Stdout)
		os.Exit(0)
	}

	if o.MetaSlicer.InputFilePath == "" {
		_, _ = fmt.Fprintf(os.Stderr, "необходимо указать путь к STL_FILE\n")
		flag.Usage()
		os.Exit(1)
	}

	p := metaslicer.NewMetaSlicer(o)
	err := p.Process()

	if err != nil {
		fmt.Println("ошибка при обработке файла:", err)
		os.Exit(2)
	}
}

func printVersion(w io.Writer) {
	str := fmt.Sprintf("MetaSlicer %s", Version)
	_, _ = w.Write([]byte(str))
}
