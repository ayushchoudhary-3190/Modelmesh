package backend
type Registry interface{
	Register(backend Backend) error
	Get(id string) (*Backend,error)
	GetByModel(modelName string) ([]Backend,error)
	List() 	[]Backend
	Update(backend Backend) error
	Remove(backend Backend) error
}