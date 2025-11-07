package filesystem


type Directory struct {
	Name      string
	Elements  []IFileSystemElement
}

func (d *Directory) GetName() string {
	return d.Name
}

func (d *Directory) Add(element IFileSystemElement) {
	d.Elements = append(d.Elements, element)
}

func (d *Directory) Accept(v IVisitor) {
	v.VisitDirectory(d)
}