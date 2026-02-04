package thor

type Db interface {
	Write(data string) (int, error)
}
