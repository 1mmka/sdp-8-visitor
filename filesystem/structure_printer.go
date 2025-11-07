package filesystem

import (
	"fmt"
	"strings"
)


type StructurePrinter struct {
	indentLevel int
}

func (sp *StructurePrinter) printIndent() {
	fmt.Print(strings.Repeat("  ", sp.indentLevel))
}

func (sp *StructurePrinter) VisitFile(f *File) {
	sp.printIndent()
	fmt.Printf("- file: %s (%d KB)\n", f.Name, f.Size)
}

func (sp *StructurePrinter) VisitDirectory(d *Directory) {
	sp.printIndent()
	fmt.Printf("+ directory: %s\n", d.Name)
	sp.indentLevel++
	for _, elem := range d.Elements {
		elem.Accept(sp)
	}
	sp.indentLevel--
}

func (sp *StructurePrinter) VisitShortcut(s *Shortcut) {
	sp.printIndent()
	fmt.Printf("`link ->` shortcut: %s -> %s\n", s.Name, s.Target.GetName())
}
