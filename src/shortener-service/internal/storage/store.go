package storage

type Store interface {
	Save(newUrl, originalUrl string) error
	Get(originalUrl string) (string, bool)
}
