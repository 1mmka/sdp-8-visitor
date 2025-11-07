package filesystem



type File struct {
	Name string
	Size int64
}

func (f *File) GetName() string {
	return f.Name
}

func (f *File) Accept(v IVisitor) {
	v.VisitFile(f)
}