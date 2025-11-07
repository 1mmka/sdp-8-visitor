package filesystem



type IVisitor interface {
	VisitFile(*File)
	VisitDirectory(*Directory)
	VisitShortcut(*Shortcut)
}
