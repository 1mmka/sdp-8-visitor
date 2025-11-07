package filesystem


type IFileSystemElement interface {
	GetName() string
	Accept(v IVisitor)
}