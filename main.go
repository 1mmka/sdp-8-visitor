package main

import (
	"visitor_filesystem/filesystem"
	"strconv"
)


func main () {
	documents := &filesystem.Directory{Name: "Documents"}

	for i := 1; i <= 3; i++ {
		file := &filesystem.File{
			Name: "file" + strconv.Itoa(i) + ".txt",
			Size: int64(10 * i),
		}
		documents.Add(file)
	}

	shortcut := &filesystem.Shortcut{
		Name: "file1_link",
		Target: documents.Elements[0],
	}

	documents.Add(shortcut)

	// ---------------

	printer := &filesystem.StructurePrinter{}
	documents.Accept(printer)

	// ---------------
	sizeCalculator := &filesystem.SizeCalculator{}
	documents.Accept(sizeCalculator)
	sizeCalculator.PrintTotal()
}