package filesystem


import (
	"fmt"
)


type SizeCalculator struct {
	TotalSize int64
}

func (s *SizeCalculator) VisitFile(f *File) {
	s.TotalSize += f.Size
}

func (s *SizeCalculator) VisitDirectory(d *Directory) {
	for _, elem := range d.Elements {
		elem.Accept(s)
	}
}

func (s *SizeCalculator) VisitShortcut(sc *Shortcut) {
	sc.Target.Accept(s)
}

func (s *SizeCalculator) PrintTotal() {
	fmt.Printf("Total size: %d KB\n", s.TotalSize)
}
