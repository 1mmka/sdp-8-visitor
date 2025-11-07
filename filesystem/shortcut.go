package filesystem


type Shortcut struct {
	Name   string
	Target IFileSystemElement
}

func (s *Shortcut) GetName() string {
	return s.Name
}

func (s *Shortcut) Accept(v IVisitor) {
	v.VisitShortcut(s)
}
