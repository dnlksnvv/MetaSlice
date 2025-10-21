package writer

import (
	"os"

	"metaslicer.local/core/handler"
)

type writer struct{}

// Writer может записывать gcode в файл.
func Writer() handler.GCodeWriter {
	return &writer{}
}

func (w writer) Write(gcode string, filename string) error {
	buf, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer buf.Close()

	_, err = buf.WriteString(gcode)
	return err
}
